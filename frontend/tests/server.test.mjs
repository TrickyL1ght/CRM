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
  await fetch(`${url}/api/sales`);
  await fetch(`${url}/api/dictionary`);
  const order = JSON.stringify({ sales: [{ supplyId: 17, livestockType: 1, weight: 20 }] });
  assert.equal((await fetch(`${url}/api/sales/create`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: order })).status, 200);
  const body = JSON.stringify({ livestockType: 1, weight: 500, commingFrom: 'Агроферма', offals: [{ offal_id: 2, quantity: 3 }] });
  await fetch(`${url}/api/supply/17`, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body });
  const error = await fetch(`${url}/api/supply/17`, { method: 'DELETE' });
  assert.equal(error.status, 400);
  assert.deepEqual(await error.json(), { error: 'Связанная продажа' });
  assert.deepEqual(received.map(({ url, method }) => [url, method]), [
    ['/supply', 'GET'], ['/sales', 'GET'], ['/dictionary', 'GET'],
    ['/sales/create', 'POST'], ['/supply/17', 'PUT'], ['/supply/17', 'DELETE'],
  ]);
  assert.equal(received[3].body, order);
  assert.equal(received[4].body, body);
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

test('Прокси передаёт авторизацию, тело и статусы административных маршрутов', async (t) => {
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
  assert.equal((await fetch(`${url}/api/admin/user`)).status, 403);
  assert.equal((await fetch(`${url}/api/user`)).status, 404);
  assert.equal((await fetch(`${url}/api/offal`)).status, 404);
  const credentials = JSON.stringify({ login: 'employee', password: 'test-password' });
  const offal = JSON.stringify({ name: 'Печень', multiple: true });
  const updatedOffal = JSON.stringify({ id: 2, name: 'Печень', multiple: false });
  const type = JSON.stringify({ name: 'Корова' });
  const routes = [
    ['GET', '/admin/user'], ['POST', '/admin/user', credentials], ['DELETE', '/admin/user/12'],
    ['GET', '/admin/offal'], ['POST', '/admin/offal', offal], ['PUT', '/admin/offal/2', updatedOffal], ['DELETE', '/admin/offal/2'],
    ['POST', '/admin/livestockType', type], ['PUT', '/admin/livestockType/3', type], ['DELETE', '/admin/livestockType/3'],
  ];
  for (const [method, path, body] of routes) {
    const response = await fetch(`${url}/api${path}`, {
      method, body, headers: { Authorization: 'Bearer admin', 'Content-Type': 'application/json' },
    });
    assert.equal(response.status, 200);
    assert.deepEqual(await response.json(), { url: path, method, auth: 'Bearer admin', body: body ?? '' });
  }
});
