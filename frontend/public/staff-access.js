import { api, app, errorText, html, loading, notice, staffPath } from './shared.js';

const slugField = (slug) => `<label>Код ресторана<input name="slug" value="${html(slug)}" required
  minlength="2" maxlength="64" pattern="[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*"
  autocapitalize="off" spellcheck="false" placeholder="Например, italia"></label>`;
const usernameField = `<label>Логин<input name="username" autocomplete="username" autocapitalize="off"
  spellcheck="false" minlength="2" maxlength="64" required></label>`;

export function staffAccess({ slug = '', mode = 'login' } = {}) {
  const signup = mode !== 'login';
  const create = mode === 'create';
  const reset = mode === 'reset';
  document.title = `${signup ? 'Регистрация' : 'Вход для сотрудников'} — TableFlow`;
  app.innerHTML = `<section class="staff-access">
    <div class="access-intro">
      <p class="eyebrow">TableFlow · для сотрудников</p>
      <h1>Панель хостес</h1>
      <p>Очередь гостей, посадка и управление столами.</p>
    </div>
    <div class="access-form">
      <h2>${reset ? 'Восстановить пароль' : create ? 'Создать ресторан' : signup ? 'Регистрация по приглашению' : 'Вход в панель'}</h2>
      ${create ? '<p class="muted">Вы получите учётную запись владельца и сможете приглашать сотрудников.</p>' : ''}
      ${reset ? '<p class="muted">Введите резервный код или одноразовый код, полученный у владельца ресторана.</p>' : ''}
      ${mode === 'join' ? '<p class="muted">Попросите владельца ресторана создать одноразовое приглашение.</p>' : ''}
      <form class="stack" id="staff-access">
        ${create ? '<label>Название ресторана<input name="name" minlength="2" maxlength="255" required></label>' : ''}
        ${slugField(slug)}
        ${mode === 'join' ? '<label>Код приглашения<input name="invite" autocapitalize="off" spellcheck="false" minlength="32" maxlength="32" required></label>' : ''}
        ${reset ? '<label>Код восстановления<input name="code" autocapitalize="off" spellcheck="false" minlength="32" maxlength="32" required></label>' : ''}
        ${usernameField}
        <label>Пароль<input name="password" type="password" autocomplete="${signup ? 'new-password' : 'current-password'}"
          maxlength="128" ${signup ? 'minlength="10"' : ''} required></label>
        ${signup ? '<label>Повторите пароль<input name="confirmation" type="password" autocomplete="new-password" maxlength="128" required></label>' : ''}
        <p class="notice" role="alert" hidden></p>
        <button class="button" type="submit">${reset ? 'Сохранить новый пароль' : create ? 'Создать ресторан' : signup ? 'Зарегистрироваться' : 'Войти'} <span aria-hidden="true">→</span></button>
      </form>
      <div class="access-links">
        ${!signup ? '<a class="text-link" href="/hostess?mode=reset">Забыли пароль?</a>' : ''}
        ${signup ? '<a class="text-link" href="/hostess">Уже есть аккаунт? Войти</a>' : ''}
        ${!create ? '<a class="text-link" href="/hostess?mode=create">Создать ресторан</a>' : ''}
        ${mode !== 'join' ? '<a class="text-link" href="/hostess?mode=join">Зарегистрироваться по приглашению</a>' : ''}
      </div>
    </div>
  </section>`;
  const form = app.querySelector('form');
  if (mode === 'login' && new URLSearchParams(location.search).get('reset') === 'done') {
    notice(form.querySelector('.notice'), 'Пароль изменён. Войдите с новым паролем.');
  }
  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(form));
    const feedback = form.querySelector('.notice');
    notice(feedback);
    if (signup && data.password !== data.confirmation) {
      notice(feedback, 'Пароли не совпадают.');
      form.elements.confirmation.focus();
      return;
    }
    delete data.confirmation;
    loading(form, true);
    try {
      const session = await api(reset ? '/staff/reset' : create ? '/staff/register' : signup ? '/staff/join' : '/staff/session',
        { method: 'POST', body: data });
      location.replace(reset ? '/hostess?reset=done' : staffPath(session.slug));
    } catch (error) {
      notice(feedback, error.message === 'Ошибка API' ? errorText(error) : error.message);
      loading(form, false);
    }
  });
}

export function addStaffLogout() {
  const button = document.querySelector('#staff-logout');
  button.hidden = false;
  button.addEventListener('click', async () => {
    const feedback = document.querySelector('#logout-feedback');
    button.disabled = true;
    notice(feedback);
    try {
      await api('/staff/session', { method: 'DELETE', body: {} });
      location.replace('/hostess');
    } catch (error) {
      notice(feedback, errorText(error));
      button.disabled = false;
    }
  });
}
