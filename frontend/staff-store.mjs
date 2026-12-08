import { createHash, randomBytes, scrypt, timingSafeEqual } from 'node:crypto';
import { promisify } from 'node:util';
import { DatabaseSync } from 'node:sqlite';

const derive = promisify(scrypt);
const hash = (value) => createHash('sha256').update(value).digest('hex');
export const randomToken = () => randomBytes(32).toString('hex');

export async function passwordHash(password) {
  const salt = randomBytes(16).toString('hex');
  return salt + ':' + (await derive(password, salt, 64)).toString('hex');
}

export async function passwordMatches(password, saved) {
  const [salt, key] = (saved || '00000000000000000000000000000000:' + '0'.repeat(128)).split(':');
  const actual = await derive(password, salt, 64);
  return Boolean(saved) && timingSafeEqual(actual, Buffer.from(key, 'hex'));
}

export function createStaffStore(file) {
  const db = new DatabaseSync(file);
  db.exec(`
    PRAGMA journal_mode = WAL;
    PRAGMA busy_timeout = 5000;
    CREATE TABLE IF NOT EXISTS tenants (
      slug TEXT PRIMARY KEY,
      restaurant_id TEXT UNIQUE
    ) STRICT;
    CREATE TABLE IF NOT EXISTS accounts (
      id INTEGER PRIMARY KEY,
      slug TEXT NOT NULL REFERENCES tenants(slug),
      username TEXT NOT NULL,
      password TEXT NOT NULL,
      role TEXT NOT NULL CHECK(role IN ('owner', 'staff')),
      UNIQUE (slug, username)
    ) STRICT;
    CREATE TABLE IF NOT EXISTS sessions (
      token TEXT PRIMARY KEY,
      account_id INTEGER NOT NULL REFERENCES accounts(id),
      expires INTEGER NOT NULL
    ) STRICT;
    CREATE TABLE IF NOT EXISTS invitations (
      token TEXT PRIMARY KEY,
      slug TEXT NOT NULL REFERENCES tenants(slug),
      expires INTEGER NOT NULL
    ) STRICT;
    CREATE TABLE IF NOT EXISTS password_resets (
      account_id INTEGER PRIMARY KEY REFERENCES accounts(id),
      token TEXT NOT NULL,
      expires INTEGER NOT NULL
    ) STRICT;
    CREATE TABLE IF NOT EXISTS guest_tickets (
      restaurant_id TEXT NOT NULL,
      guest TEXT NOT NULL,
      token TEXT,
      until_ms INTEGER NOT NULL,
      PRIMARY KEY (restaurant_id, guest)
    ) STRICT;
  `);

  if (!db.prepare('PRAGMA table_info(accounts)').all().some(({ name }) => name === 'disabled')) {
    db.exec('ALTER TABLE accounts ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0');
  }

  function transaction(operation) {
    db.exec('BEGIN IMMEDIATE');
    try {
      const result = operation();
      db.exec('COMMIT');
      return result;
    } catch (error) {
      db.exec('ROLLBACK');
      throw error;
    }
  }

  const account = db.prepare('SELECT * FROM accounts WHERE slug = ? AND username = ?');
  const addAccount = db.prepare('INSERT INTO accounts (slug, username, password, role) VALUES (?, ?, ?, ?)');
  const addTenant = db.prepare('INSERT OR IGNORE INTO tenants (slug) VALUES (?)');
  const activateTenant = db.prepare('UPDATE tenants SET restaurant_id = ? WHERE slug = ? AND restaurant_id IS NULL');

  return {
    account: (slug, username) => account.get(slug, username),
    reserve: (slug) => Boolean(addTenant.run(slug).changes),
    release: (slug) => db.prepare('DELETE FROM tenants WHERE slug = ? AND restaurant_id IS NULL').run(slug),
    activate(slug, restaurantID, username, password) {
      return transaction(() => {
        if (!activateTenant.run(restaurantID, slug).changes) return null;
        return addAccount.run(slug, username, password, 'owner').lastInsertRowid;
      });
    },
    importTenant(slug, restaurantID, username, password) {
      return transaction(() => {
        addTenant.run(slug);
        if (activateTenant.run(restaurantID, slug).changes) {
          addAccount.run(slug, username, password, 'owner');
        }
        return account.get(slug, username);
      });
    },
    session(token) {
      if (!token) return null;
      return db.prepare(`
        SELECT a.id, a.slug, a.role, t.restaurant_id
        FROM sessions s JOIN accounts a ON a.id = s.account_id JOIN tenants t ON t.slug = a.slug
        WHERE s.token = ? AND s.expires > ? AND a.disabled = 0 AND t.restaurant_id IS NOT NULL
      `).get(hash(token), Date.now());
    },
    startSession(token, accountID, expires) {
      db.prepare('DELETE FROM sessions WHERE expires <= ?').run(Date.now());
      db.prepare('INSERT INTO sessions VALUES (?, ?, ?)').run(hash(token), accountID, expires);
    },
    endSession(token) {
      if (token) db.prepare('DELETE FROM sessions WHERE token = ?').run(hash(token));
    },
    invite(slug, token, expires) {
      db.prepare('DELETE FROM invitations WHERE expires <= ?').run(Date.now());
      db.prepare('INSERT INTO invitations VALUES (?, ?, ?)').run(hash(token), slug, expires);
    },
    team(slug) {
      return {
        accounts: db.prepare('SELECT id, username, role, disabled FROM accounts WHERE slug = ? ORDER BY role, username').all(slug),
        invitations: db.prepare('SELECT token AS id, expires FROM invitations WHERE slug = ? AND expires > ? ORDER BY expires DESC')
          .all(slug, Date.now()),
      };
    },
    setDisabled(slug, id, disabled) {
      return transaction(() => {
        const updated = db.prepare("UPDATE accounts SET disabled = ? WHERE id = ? AND slug = ? AND role = 'staff'")
          .run(Number(disabled), id, slug).changes;
        if (updated && disabled) {
          db.prepare('DELETE FROM sessions WHERE account_id = ?').run(id);
          db.prepare('DELETE FROM password_resets WHERE account_id = ?').run(id);
        }
        return Boolean(updated);
      });
    },
    revokeInvite(slug, id) {
      return Boolean(db.prepare('DELETE FROM invitations WHERE slug = ? AND token = ?').run(slug, id).changes);
    },
    issueReset(slug, requestedID, currentID, token, expires) {
      const account = db.prepare("SELECT id FROM accounts WHERE slug = ? AND disabled = 0 AND id = ? AND (role = 'staff' OR id = ?)")
        .get(slug, requestedID, currentID);
      if (!account) return false;
      db.prepare('INSERT OR REPLACE INTO password_resets VALUES (?, ?, ?)').run(account.id, hash(token), expires);
      return true;
    },
    resetPassword(slug, name, token, password) {
      return transaction(() => {
        const current = account.get(slug, name);
        if (!current || current.disabled) return false;
        const consumed = db.prepare('DELETE FROM password_resets WHERE account_id = ? AND token = ? AND expires > ?')
          .run(current.id, hash(token), Date.now()).changes;
        if (!consumed) return false;
        db.prepare('UPDATE accounts SET password = ? WHERE id = ?').run(password, current.id);
        db.prepare('DELETE FROM sessions WHERE account_id = ?').run(current.id);
        return true;
      });
    },
    guestTicket(rid, guest) {
      return db.prepare('SELECT token, until_ms FROM guest_tickets WHERE restaurant_id = ? AND guest = ? AND until_ms > ?')
        .get(rid, hash(guest), Date.now());
    },
    beginGuestTicket(rid, guest) {
      db.prepare('DELETE FROM guest_tickets WHERE until_ms <= ?').run(Date.now());
      return Boolean(db.prepare('INSERT OR IGNORE INTO guest_tickets VALUES (?, ?, NULL, ?)')
        .run(rid, hash(guest), Date.now() + 30000).changes);
    },
    saveGuestTicket(rid, guest, token) {
      db.prepare('UPDATE guest_tickets SET token = ?, until_ms = ? WHERE restaurant_id = ? AND guest = ?')
        .run(token, Date.now() + 7 * 86400000, rid, hash(guest));
    },
    clearGuestTicket(rid, guest, token = null) {
      db.prepare('DELETE FROM guest_tickets WHERE restaurant_id = ? AND guest = ? AND token IS ?').run(rid, hash(guest), token);
    },
    join(slug, token, username, password) {
      return transaction(() => {
        const accepted = db.prepare('DELETE FROM invitations WHERE token = ? AND slug = ? AND expires > ?')
          .run(hash(token), slug, Date.now()).changes;
        if (!accepted) return { error: 'invalid_invite' };
        if (account.get(slug, username)) throw Object.assign(new Error('Этот логин уже занят в выбранном ресторане.'), { status: 409 });
        return { accountID: addAccount.run(slug, username, password, 'staff').lastInsertRowid };
      });
    },
  };
}
