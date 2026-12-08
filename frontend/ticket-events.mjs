const finalStatus = new Set(['seated', 'cancelled', 'no_show']);

export function createTicketEvents(upstream) {
  const byEntry = new Map();

  function changed(entryID) {
    for (const refresh of byEntry.get(entryID) ?? []) void refresh();
  }

  function stream(response, token) {
    let entryID;
    let lastSnapshot;
    let checking = false;
    let requested = false;
    const connection = new AbortController();
    const url = new URL('/api/v1/queue/status/' + token, upstream);

    response.writeHead(200, {
      'Content-Type': 'text/event-stream; charset=utf-8',
      'Cache-Control': 'no-cache, no-store, no-transform',
      'X-Accel-Buffering': 'no',
    });
    response.write('retry: 1500\n\n');
    const timer = setInterval(() => { void refresh(); }, 6000);
    response.on('close', () => {
      connection.abort();
      clearInterval(timer);
      if (!entryID) return;
      const listeners = byEntry.get(entryID);
      listeners.delete(refresh);
      if (!listeners.size) byEntry.delete(entryID);
    });

    function send(event, data) {
      if (!response.destroyed && !response.writableEnded &&
        !response.write(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`)) response.end();
    }

    async function refresh() {
      if (connection.signal.aborted || response.writableEnded) return;
      if (checking) {
        requested = true;
        return;
      }
      checking = true;
      try {
        const result = await fetch(url, {
          redirect: 'manual',
          signal: AbortSignal.any([connection.signal, AbortSignal.timeout(5000)]),
        });
        if (!result.ok) {
          send('unavailable', result.status);
          if (result.status === 404) response.end();
          return;
        }
        const ticket = await result.json();
        if (connection.signal.aborted) return;
        if (!entryID && ticket.id) {
          entryID = ticket.id;
          if (!byEntry.has(entryID)) byEntry.set(entryID, new Set());
          byEntry.get(entryID).add(refresh);
        }
        const snapshot = JSON.stringify(ticket);
        if (snapshot !== lastSnapshot) {
          lastSnapshot = snapshot;
          send('ticket', ticket);
        } else {
          send('ping', null);
        }
        if (finalStatus.has(ticket.status)) response.end();
      } catch {
        send('unavailable', 502);
      } finally {
        checking = false;
        if (requested) {
          requested = false;
          void refresh();
        }
      }
    }

    void refresh();
  }

  return { stream, changed };
}
