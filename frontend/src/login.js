import { request } from './api.js';

const form = document.querySelector('#auth-form');
const message = document.querySelector('#auth-message');
const submit = document.querySelector('#submit');

form.addEventListener('submit', async (event) => {
  event.preventDefault();
  submit.disabled = true;
  try {
    const body = JSON.stringify(Object.fromEntries(new FormData(form)));
    const data = await request('/auth/login', { method: 'POST', body });
    sessionStorage.setItem('token', data.token);
    if (typeof data.is_admin === 'boolean') {
      sessionStorage.setItem('is_admin', String(data.is_admin));
    } else {
      sessionStorage.removeItem('is_admin');
    }
    location.replace('/');
  } catch (error) {
    message.textContent = error.message;
  } finally {
    submit.disabled = false;
  }
});
