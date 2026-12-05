import test from 'node:test';
import assert from 'node:assert/strict';
import http from 'node:http';
import { once } from 'node:events';
import { createServer } from '../server.mjs';

async function listen(server) {
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  return `http://127.0.0.1:${server.address().port}`;
}

test('Статика и прокси сохраняют маршрут, метод, тело и HTTP-ошибку API', async (t) => {
  const received = [];
  const backend = http.createServer(async (req, res) => {
    let body = '';
    for await (const chunk of req) body += chunk;
    received.push({ url: req.url, method: req.method, body });
    res.writeHead(req.method === 'DELETE' ? 400 : 200, { 'Content-Type': 'application/json' });
    res.end(req.method === 'DELETE' ? '{"error":"Связанная продажа"}' : '[]');
  });
  const backendUrl = await listen(backend);
  t.after(() => backend.close());
  const frontend = createServer(new URL(backendUrl));
  const url = await listen(frontend);
  t.after(() => frontend.close());
  const html = await fetch(url);
  assert.match(await html.text(), /МясоПром/);
  assert.equal(html.headers.get('content-type'), 'text/html; charset=utf-8');
  for (const asset of ['app.js', 'api.js', 'domain.js', 'styles.css']) assert.equal((await fetch(`${url}/src/${asset}`)).status, 200);
  await fetch(`${url}/api/supply`);
  await fetch(`${url}/api/offal`);
  await fetch(`${url}/api/sales`);
  await fetch(`${url}/api/dictionary`);
  const order = JSON.stringify({ sales: [{ supplyId: 17, livestockType: 1, weight: 20 }] });
  assert.equal((await fetch(`${url}/api/sales/create`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: order })).status, 200);
  const body = JSON.stringify({ livestockType: 1, weight: 500, commingFrom: 'Агроферма' });
  await fetch(`${url}/api/supply/17`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body });
  const offal = JSON.stringify({ id: 2, name: 'Печень', multiple: true });
  assert.equal((await fetch(`${url}/api/offal/2`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: offal })).status, 200);
  const error = await fetch(`${url}/api/supply/17`, { method: 'DELETE' });
  assert.equal(error.status, 400);
  assert.deepEqual(await error.json(), { error: 'Связанная продажа' });
  assert.deepEqual(received.map(({ url, method }) => [url, method]), [
    ['/supply', 'GET'], ['/offal', 'GET'], ['/sales', 'GET'], ['/dictionary', 'GET'],
    ['/sales/create', 'POST'], ['/supply/17', 'PUT'], ['/offal/2', 'PUT'], ['/supply/17', 'DELETE'],
  ]);
  assert.equal(received[4].body, order);
  assert.equal(received[5].body, body);
  assert.equal(received[6].body, offal);
  assert.equal((await fetch(`${url}/.env`)).status, 404);
  assert.equal((await fetch(`${url}/api/arbitrary`)).status, 404);
});

test('Недоступный backend возвращает понятную ошибку 502', async (t) => {
  const unused = http.createServer();
  const target = await listen(unused);
  await new Promise((resolve) => unused.close(resolve));
  const server = createServer(new URL(target));
  const url = await listen(server);
  t.after(() => server.close());
  const response = await fetch(`${url}/api/supply`);
  assert.equal(response.status, 502);
  assert.match((await response.json()).error, /API недоступен/);
});

test('Форма входа доступна, прокси передаёт запросы входа и выхода', async (t) => {
  const backend = http.createServer((req, res) => {
    res.end(JSON.stringify({ path: req.url, method: req.method, auth: req.headers.authorization }));
  });
  const target = await listen(backend);
  t.after(() => backend.close());
  const server = createServer(new URL(target));
  const url = await listen(server);
  t.after(() => server.close());
  assert.match(await (await fetch(url + '/login')).text(), /id="auth-form"/);
  assert.equal((await fetch(url + '/src/login.js')).status, 200);
  assert.equal((await fetch(url + '/api/auth/register', { method: 'POST' })).status, 404);
  for (const action of ['login', 'logout']) {
    const path = '/auth/' + action;
    const res = await fetch(url + '/api' + path, { method: 'POST', headers: { Authorization: 'Bearer test' } });
    assert.deepEqual(await res.json(), { path, method: 'POST', auth: 'Bearer test' });
  }
});

test('Прокси передаёт авторизацию, тело и статусы маршрутов пользователей', async (t) => {
  const backend = http.createServer(async (req, res) => {
    let body = '';
    for await (const chunk of req) body += chunk;
    res.writeHead(req.headers.authorization === 'Bearer admin' ? 200 : 403, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ url: req.url, method: req.method, auth: req.headers.authorization, body }));
  });
  const target = await listen(backend);
  t.after(() => backend.close());
  const frontend = createServer(new URL(target));
  const url = await listen(frontend);
  t.after(() => frontend.close());

  const html = await (await fetch(url)).text();
  assert.match(html, /id="user-form"/);
  assert.equal((await fetch(`${url}/api/user`)).status, 403);
  const credentials = JSON.stringify({ login: 'employee', password: 'test-password' });
  for (const [method, path, body] of [['GET', '/user'], ['POST', '/user', credentials], ['DELETE', '/user/12']]) {
    const response = await fetch(`${url}/api${path}`, {
      method, body, headers: { Authorization: 'Bearer admin', 'Content-Type': 'application/json' },
    });
    assert.equal(response.status, 200);
    assert.deepEqual(await response.json(), { url: path, method, auth: 'Bearer admin', body: body ?? '' });
  }
});
