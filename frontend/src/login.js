import { request } from './api.js';

const form = document.querySelector('#auth-form');
const message = document.querySelector('#auth-message');
const submit = document.querySelector('#submit');
const toggle = document.querySelector('#switch');
let registering = false;

function changeMode() {
  registering = !registering;
  document.querySelector('#auth-title').textContent = registering ? 'Регистрация' : 'Вход';
  submit.textContent = registering ? 'Зарегистрироваться' : 'Войти';
  toggle.textContent = registering ? 'Перейти ко входу' : 'Создать аккаунт';
  form.elements.password.autocomplete = registering ? 'new-password' : 'current-password';
  form.elements.password.value = '';
  message.textContent = registering ? 'Пароль должен содержать от 8 символов до 72 байт.' : '';
}

toggle.addEventListener('click', changeMode);
form.addEventListener('submit', async (event) => {
  event.preventDefault();
  submit.disabled = toggle.disabled = true;
  try {
    const body = JSON.stringify(Object.fromEntries(new FormData(form)));
    if (registering) {
      await request('/auth/register', { method: 'POST', body });
      changeMode();
      message.textContent = 'Аккаунт создан. Введите пароль для входа.';
      form.elements.password.focus();
    } else {
      const data = await request('/auth/login', { method: 'POST', body });
      sessionStorage.setItem('token', data.token);
      location.replace('/');
    }
  } catch (error) {
    message.textContent = error.message;
  } finally {
    submit.disabled = toggle.disabled = false;
  }
});
