import { api } from './api.js';
import { livestockName, escapeHTML as e, number, date, remaining, filterSupplies, supplyPayload, orderPayload } from './domain.js';

const $ = (selector) => document.querySelector(selector);
const state = { supplies: [], sales: [], offals: [], types: [], errors: {}, loading: true, editing: null, deleting: null, saving: false };
const adminRole = sessionStorage.getItem('is_admin');
const users = { items: [], loading: false, loaded: false, error: null };
const pages = {
  supplies: ['Поставки', 'От поступления до остатка — все партии в одном месте.', 'Реестр поставок', 'Все зарегистрированные партии сырья'],
  sales: ['Продажи', 'Реализация сырья по зарегистрированным поставкам.', 'Реестр продаж', 'Продажи, зарегистрированные в системе'],
  types: ['Виды сырья', 'Виды сырья, доступные в форме поставки.', 'Справочник видов сырья', ''],
  offals: ['Субпродукты', 'Справочник субпродуктов для комплектации поставок.', 'Справочник субпродуктов', 'Доступные позиции для новых партий'],
  users: ['Пользователи', 'Управление доступом к CRM.', 'Учётные записи', 'Пользователи, которые могут войти в CRM'],
};
let toastTimer;
const canViewDictionaries = () => users.error?.status !== 403
  && (adminRole === 'true' || (adminRole === null && users.loaded && !users.error));
const dictionaries = {
  types: { label: 'вид сырья', create: api.createLivestockType, update: api.updateLivestockType, remove: api.deleteLivestockType },
  offals: { label: 'субпродукт', create: api.createOffal, update: api.updateOffal, remove: api.deleteOffal },
};

function page() {
  const requested = location.hash.slice(1);
  if (Object.hasOwn(dictionaries, requested) && !canViewDictionaries()) return 'supplies';
  return Object.hasOwn(pages, requested) ? requested : 'supplies';
}

const filtered = () => filterSupplies(state.supplies, Object.fromEntries(new FormData($('#filters'))), state.types);
const typeName = (id) => livestockName(id, state.types);
const offalName = (id) => state.offals.find((offal) => offal.id === id)?.name || `#${id}`;
const option = (id, name) => `<option value="${e(id)}">${e(name)}</option>`;

function toast(message) {
  clearTimeout(toastTimer);
  $('#toast').textContent = message;
  $('#toast').hidden = false;
  toastTimer = setTimeout(() => { $('#toast').hidden = true; }, 5000);
}

function empty(title, description, retry = false) {
  return `<div class="empty"><span class="empty-icon" aria-hidden="true">▤</span><h3>${e(title)}</h3><p>${e(description)}</p>${retry ? '<button class="button secondary" data-action="retry">Повторить загрузку</button>' : ''}</div>`;
}

function renderMetrics() {
  const weight = state.supplies.reduce((sum, item) => sum + (item.weight ?? 0), 0);
  const sold = state.sales.reduce((sum, item) => sum + item.weight, 0);
  $('#metric-count').textContent = state.errors.supplies || state.loading ? '—' : number(state.supplies.length);
  $('#supply-count').textContent = state.errors.supplies || state.loading ? '—' : number(state.supplies.length);
  $('#metric-weight').textContent = state.errors.supplies || state.loading ? '—' : number(weight);
  $('#metric-sold').textContent = state.errors.sales || state.loading ? '—' : number(sold);
  $('#metric-remaining').textContent = state.errors.supplies || state.errors.sales || state.loading ? '—' : number(weight - sold);
}

function render() {
  const current = page();
  const isUsersPage = current === 'users';
  const dictionary = dictionaries[current];
  const loading = isUsersPage ? users.loading : state.loading;
  const accessDenied = adminRole === 'false' || users.error?.status === 403;
  const config = pages[current];
  document.title = `${config[0]} — МясоПром CRM`;
  $('#page-title').textContent = config[0];
  $('#breadcrumb-current').textContent = config[0];
  $('#page-description').textContent = config[1];
  $('#page-eyebrow').textContent = isUsersPage ? 'АДМИНИСТРИРОВАНИЕ' : 'УПРАВЛЕНИЕ СЫРЬЁМ';
  $('#table-description').textContent = config[3];
  $('#table-title').firstChild.textContent = `${config[2]} `;
  document.querySelectorAll('[data-page]').forEach((link) => {
    if (Object.hasOwn(dictionaries, link.dataset.page)) link.hidden = !canViewDictionaries();
    link.classList.toggle('active', link.dataset.page === current);
    if (link.dataset.page === current) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  });
  $('#filters').hidden = current !== 'supplies';
  $('#add-supply').hidden = current !== 'supplies';
  $('#add-supply').disabled = state.loading || Boolean(state.errors.dictionary) || !state.types.length;
  $('#add-sale').hidden = current !== 'sales';
  $('#add-sale').disabled = state.loading || Boolean(state.errors.supplies || state.errors.sales)
    || !state.supplies.some((item) => remaining(item, state.sales) > 0);
  $('#users-link').hidden = accessDenied || (adminRole !== 'true' && !users.loaded);
  $('#add-user').hidden = !isUsersPage || accessDenied;
  $('#add-user').disabled = !users.loaded || users.loading || Boolean(users.error);
  $('#add-dictionary').hidden = !dictionary;
  $('#add-dictionary').disabled = loading || Boolean(state.errors.dictionary);
  if (dictionary) $('#add-dictionary').textContent = `Добавить ${dictionary.label}`;
  $('.metrics').hidden = isUsersPage;
  $('.footer-note').hidden = isUsersPage || current === 'types';
  $('#refresh').disabled = loading || (isUsersPage && adminRole === 'false');
  $('#table-container').setAttribute('aria-busy', String(loading));
  renderMetrics();
  const errors = isUsersPage ? [users.error?.message].filter(Boolean)
    : Object.entries(state.errors).map(([key, message]) => `${pages[key]?.[0] || 'Справочник'} — ${message}`);
  $('#load-error').hidden = !errors.length;
  $('#load-error').textContent = errors.join(' ');
  if (loading) {
    $('#table-container').innerHTML = empty('Загружаем данные', 'Получаем информацию с сервера…');
    $('#table-summary').textContent = 'Загружаем данные…';
    $('#result-count').textContent = '—';
    return;
  }
  if ((isUsersPage && (accessDenied || users.error)) || state.errors[current] || (dictionary && state.errors.dictionary)) {
    $('#table-container').innerHTML = isUsersPage && accessDenied
      ? empty('Доступ ограничен', 'Управление пользователями доступно администраторам.')
      : empty('Не удалось загрузить данные', 'Проверьте доступность API и повторите попытку.', true);
    $('#result-count').textContent = '—';
    $('#table-summary').textContent = 'Данные недоступны';
    return;
  }
  if (current === 'supplies') renderSupplies();
  else if (current === 'sales') renderSales();
  else if (isUsersPage) renderUsers();
  else renderDictionary(current);
}

function renderSupplies() {
  const items = filtered();
  $('#result-count').textContent = number(items.length);
  $('#table-summary').textContent = `Показано ${number(items.length)} из ${number(state.supplies.length)} поставок`;
  if (!items.length) {
    $('#table-container').innerHTML = state.supplies.length
      ? empty('Поставки не найдены', 'Измените поисковый запрос или сбросьте фильтры.')
      : empty('Первая поставка — начало порядка', 'Нажмите «Новая поставка», чтобы зарегистрировать первую партию сырья.');
    return;
  }
  $('#table-container').innerHTML = `<table><thead><tr><th>№ поставки</th><th>Поставщик</th><th>Вид сырья</th><th>Поступление</th><th class="numeric">Вес, кг</th><th class="numeric">Остаток, кг</th><th>Субпродукты</th><th><span class="sr-only">Действия</span></th></tr></thead><tbody>${items.map((item) => `<tr class="record-row" data-record-id="${e(item.id)}">
    <td><button class="record-link" data-action="view" data-id="${e(item.id)}" aria-label="Открыть поставку ${e(item.id)}">#${e(item.id)}</button></td><td class="supplier" title="${e(item.commingFrom)}">${e(item.commingFrom || 'Не указан')}</td>
    <td><span class="badge">${e(typeName(item.livestockType))}</span></td>
    <td>${e(date(item.dateOfReceipt))}</td><td class="numeric">${number(item.weight ?? 0)}</td><td class="numeric">${state.errors.sales ? '—' : number(remaining(item, state.sales))}</td>
    <td title="${e((item.offals || []).map((offal) => offalName(offal.offal_id)).join(', '))}">${item.offals?.length ? `${item.offals.length} поз.` : '—'}</td>
    <td><div class="row-actions"><button class="icon-button" data-action="edit" data-id="${e(item.id)}" aria-label="Редактировать поставку ${e(item.id)}" title="Редактировать" ${state.errors.dictionary ? 'disabled' : ''}>✎</button><button class="icon-button" data-action="delete" data-id="${e(item.id)}" aria-label="Удалить поставку ${e(item.id)}" title="Удалить">×</button></div></td></tr>`).join('')}</tbody></table>`;
}

function renderSales() {
  const items = [...state.sales].sort((a, b) => b.date - a.date || b.sales_id - a.sales_id);
  $('#result-count').textContent = number(items.length);
  $('#table-summary').textContent = `Всего продаж: ${number(items.length)}`;
  $('#table-container').innerHTML = !items.length
    ? empty('Продаж пока нет', $('#add-sale').disabled ? 'Для продажи нужна поставка с доступным остатком.' : 'Нажмите «Новая продажа», чтобы зарегистрировать реализацию.')
    : `<table><thead><tr><th>№ продажи</th><th>Поставка</th><th>Вид сырья</th><th>Субпродукт</th><th>Дата продажи</th><th class="numeric">Вес, кг</th></tr></thead><tbody>${items.map((sale) => `
      <tr class="record-row" data-record-id="${e(sale.sales_id)}">
        <td><button class="record-link" data-action="view" data-id="${e(sale.sales_id)}" aria-label="Открыть продажу ${e(sale.sales_id)}">#${e(sale.sales_id)}</button></td>
        <td>#${e(sale.supplyId)}</td><td>${e(typeName(sale.livestockType))}</td><td>${e(sale.offalId ? offalName(sale.offalId) : '—')}</td><td>${e(date(sale.date))}</td><td class="numeric">${number(sale.weight)}</td>
      </tr>`).join('')}</tbody></table>`;
}

function renderDictionary(current) {
  const items = state[current];
  $('#result-count').textContent = number(items.length);
  $('#table-summary').textContent = `Позиций в справочнике: ${number(items.length)}`;
  $('#table-container').innerHTML = !items.length ? empty('Справочник пока пуст', 'На сервере пока нет записей.')
    : `<table><thead><tr><th>Код</th><th>Наименование</th><th><span class="sr-only">Действия</span></th></tr></thead><tbody>${items.map((item) => `
      <tr><td class="record-id">#${e(item.id)}</td><td class="supplier">${e(item.name)}</td>
        <td><div class="row-actions">
          <button class="icon-button" data-action="edit-dictionary" data-id="${e(item.id)}" aria-label="Редактировать «${e(item.name)}»" title="Редактировать"><span aria-hidden="true">✎</span></button>
          <button class="icon-button" data-action="delete-dictionary" data-id="${e(item.id)}" aria-label="Удалить «${e(item.name)}»" title="Удалить"><span aria-hidden="true">🗑︎</span></button>
        </div></td>
      </tr>`).join('')}</tbody></table>`;
}

function openRecord(id) {
  const isSupply = page() === 'supplies';
  const record = isSupply ? state.supplies.find((item) => item.id === id) : state.sales.find((item) => item.sales_id === id);
  if (!record) return;
  const type = record.livestockType ? `${typeName(record.livestockType)} (№ ${record.livestockType})` : '—';
  let fields;
  let related = '';
  if (isSupply) {
    const sales = record.sale ?? state.sales.filter((sale) => sale.supplyId === id);
    const balance = !Array.isArray(record.sale) && state.errors.sales ? '—' : `${number(remaining(record, sales))} кг`;
    fields = [
      ['№ поставки', id], ['Поставщик', record.commingFrom || '—'], ['Вид сырья', type],
      ['Дата поступления', date(record.dateOfReceipt)], ['Вес партии', `${number(record.weight ?? 0)} кг`], ['Остаток', balance],
    ];
    const offals = (record.offals ?? []).map((offal) => `<li>${e(offalName(offal.offal_id))} · ${number(offal.quantity)} шт.</li>`).join('');
    const salesList = sales.map((sale) => `<li>№ ${e(sale.sales_id)} · ${e(date(sale.date))} · ${number(sale.weight)} кг · ${e(typeName(sale.livestockType))}${sale.offalId ? ` · ${e(offalName(sale.offalId))}` : ''}</li>`).join('');
    related = `<section class="record-section"><h3>Субпродукты</h3>${offals ? `<ul>${offals}</ul>` : '<p>Нет субпродуктов</p>'}</section>
      <section class="record-section"><h3>Продажи по поставке</h3>${salesList ? `<ul>${salesList}</ul>` : `<p>${balance === '—' ? 'Продажи недоступны' : 'Продаж пока нет'}</p>`}</section>`;
  } else {
    fields = [
      ['№ продажи', id], ['№ поставки', record.supplyId], ['Вид сырья', type],
      ['Субпродукт', record.offalId ? `${offalName(record.offalId)} (№ ${record.offalId})` : '—'],
      ['Дата продажи', date(record.date)], ['Вес продажи', `${number(record.weight)} кг`],
    ];
  }
  $('#record-title').textContent = `${isSupply ? 'Поставка' : 'Продажа'} № ${id}`;
  $('#record-content').innerHTML = `<dl class="record-details">${fields.map(([label, value]) => `<div><dt>${label}</dt><dd>${e(value)}</dd></div>`).join('')}</dl>${related}`;
  $('#record-dialog').showModal();
}

function renderUsers() {
  const items = [...users.items].sort((a, b) => a.Login.localeCompare(b.Login, 'ru') || a.Id - b.Id);
  $('#result-count').textContent = number(items.length);
  $('#table-summary').textContent = `Всего учётных записей — ${number(items.length)}`;
  $('#table-container').innerHTML = !items.length
    ? empty('Пользователей пока нет', 'Нажмите «Новый пользователь», чтобы создать учётную запись.')
    : `<table><thead><tr><th>ID</th><th>Логин</th><th><span class="sr-only">Действия</span></th></tr></thead><tbody>${items.map((user) => `<tr>
      <td class="record-id">#${e(user.Id)}</td><td class="supplier" title="${e(user.Login)}">${e(user.Login)}</td>
      <td><div class="row-actions"><button class="icon-button" data-action="delete-user" data-id="${e(user.Id)}" aria-label="Удалить пользователя ${e(user.Login)}" title="Удалить">×</button></div></td>
    </tr>`).join('')}</tbody></table>`;
}

async function loadUsers() {
  if (users.loading || adminRole === 'false') return;
  users.loading = true;
  render();
  try {
    const items = (await api.users()) ?? [];
    if (!Array.isArray(items) || items.some((user) => !Number.isSafeInteger(user?.Id) || typeof user.Login !== 'string')) {
      throw new Error('Сервер вернул некорректный список пользователей.');
    }
    users.items = items;
    users.error = null;
  } catch (error) {
    users.items = [];
    users.error = error;
  } finally {
    users.loading = false;
    users.loaded = true;
    render();
  }
}

const refreshPage = () => page() === 'users' ? loadUsers() : load();

function showPage() {
  if (page() === 'users' && adminRole !== 'false' && !users.loaded && !users.loading) {
    loadUsers();
  } else {
    render();
  }
}

async function load() {
  if (state.loading && state.initialized) return;
  state.initialized = true;
  state.loading = true;
  state.errors = {};
  render();
  const keys = ['supplies', 'sales', 'dictionary'];
  const results = await Promise.allSettled(keys.map((key) => api[key]()));
  results.forEach((result, index) => {
    const key = keys[index];
    if (key === 'dictionary') {
      const { LivestockType, Offals } = result.value ?? {};
      if ([LivestockType, Offals].every((items) => items === null || Array.isArray(items))) {
        state.types = LivestockType ?? [];
        state.offals = Offals ?? [];
      } else {
        state.types = [];
        state.offals = [];
        state.errors.dictionary = result.reason?.message || 'Сервер вернул некорректный формат данных.';
      }
    } else if (result.status === 'fulfilled' && (result.value === null || Array.isArray(result.value))) state[key] = result.value || [];
    else {
      state[key] = [];
      state.errors[key] = result.reason?.message || 'Сервер вернул некорректный формат данных.';
    }
  });
  const filter = $('#type-filter');
  const selectedType = filter.value;
  filter.innerHTML = option('', 'Все виды сырья') + state.types.map((type) => option(type.id, type.name)).join('');
  filter.value = state.types.some((type) => String(type.id) === selectedType) ? selectedType : '';
  state.loading = false;
  render();
}

function localDate(timestamp = Date.now()) {
  const d = new Date(timestamp);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

function supplyOffalOptions(supply) {
  const unlisted = (supply?.offals ?? []).filter(({ offal_id }) => !state.offals.some(({ id }) => id === offal_id));
  return [...state.offals, ...unlisted.map(({ offal_id }) => ({ id: offal_id, name: offalName(offal_id) }))];
}

function openForm(id) {
  const existing = id === undefined ? null : state.supplies.find((item) => item.id === id);
  if (id !== undefined && !existing) return;
  state.editing = existing;
  const form = $('#supply-form');
  form.reset();
  $('#form-error').hidden = true;
  $('#form-title').textContent = existing ? `Поставка #${existing.id}` : 'Новая поставка';
  form.elements.commingFrom.value = existing?.commingFrom || '';
  const type = form.elements.livestockType;
  type.innerHTML = option('', 'Выберите вид сырья') + state.types.map((item) => option(item.id, item.name)).join('');
  if (existing?.livestockType && !state.types.some((item) => item.id === existing.livestockType)) {
    type.insertAdjacentHTML('beforeend', option(existing.livestockType, typeName(existing.livestockType)));
  }
  type.value = existing?.livestockType || '';
  form.elements.dateOfReceipt.value = localDate(existing?.dateOfReceipt ? existing.dateOfReceipt * 1000 : Date.now());
  form.elements.weight.value = existing?.weight ?? '';
  const options = supplyOffalOptions(existing);
  const assigned = new Map((existing?.offals ?? []).map(({ offal_id, quantity }) => [offal_id, quantity]));
  $('#offal-options').innerHTML = options.map((offal) => {
    const checked = assigned.has(offal.id);
    return `
    <div class="offal-option">
      <label><input type="checkbox" name="offals" value="${e(offal.id)}" ${checked ? 'checked' : ''}>${e(offal.name)}</label>
      ${offal.multiple ? `<div class="offal-quantity" ${checked ? '' : 'hidden'}>
        <input type="number" name="offalQuantity:${e(offal.id)}" min="1" max="2147483647" step="1" value="${e(assigned.get(offal.id) ?? 1)}" required ${checked ? '' : 'disabled'}
          aria-label="Количество: ${e(offal.name)}"><span aria-hidden="true">шт.</span>
      </div>` : ''}
    </div>`;
  }).join('');
  $('#offal-hint').textContent = options.length ? 'Отметьте субпродукты, входящие в партию.' : 'В справочнике пока нет субпродуктов.';
  $('#supply-dialog').showModal();
}

$('#offal-options').addEventListener('change', (event) => {
  const checkbox = event.target;
  if (!checkbox.matches('[name="offals"]')) return;
  const quantity = checkbox.closest('.offal-option').querySelector('.offal-quantity');
  if (!quantity) return;
  quantity.hidden = !checkbox.checked;
  quantity.querySelector('input').disabled = !checkbox.checked;
});

function lockForm(busy) {
  state.saving = busy;
  $('#supply-form').querySelectorAll('input, select, button').forEach((input) => {
    input.disabled = busy || Boolean(input.closest('.offal-quantity[hidden]'));
  });
  $('#save-supply').textContent = busy ? 'Сохраняем…' : 'Сохранить поставку';
}

$('#supply-form').addEventListener('submit', async (event) => {
  event.preventDefault();
  if (state.saving) return;
  $('#form-error').hidden = true;
  try {
    const options = supplyOffalOptions(state.editing);
    const payload = supplyPayload(new FormData(event.currentTarget), options, state.editing);
    lockForm(true);
    await (state.editing ? api.update(payload) : api.create(payload));
    $('#supply-dialog').close();
    toast(state.editing ? 'Изменения сохранены' : 'Поставка зарегистрирована');
    await load();
  } catch (error) {
    $('#form-error').textContent = error.message;
    $('#form-error').hidden = false;
  } finally { lockForm(false); }
});

$('#confirm-delete').addEventListener('click', async () => {
  if (!state.deleting || state.saving) return;
  state.saving = true;
  $('#delete-error').hidden = true;
  $('#delete-dialog').querySelectorAll('button').forEach((button) => { button.disabled = true; });
  try {
    const { id, remove, refresh, message } = state.deleting;
    await remove(id);
    $('#delete-dialog').close();
    toast(message);
    await refresh();
  } catch (error) {
    $('#delete-error').textContent = error.message;
    $('#delete-error').hidden = false;
  } finally {
    state.saving = false;
    $('#delete-dialog').querySelectorAll('button').forEach((button) => { button.disabled = false; });
  }
});

function showDeleteDialog(title, description) {
  $('#delete-title').textContent = `${title}?`;
  $('#confirm-delete').textContent = title;
  $('#delete-description').textContent = description;
  $('#delete-error').hidden = true;
  $('#delete-dialog').showModal();
  $('#cancel-delete').focus();
}

const dictionaryForm = $('#dictionary-form');
const dictionaryDialog = $('#dictionary-dialog');

function openDictionaryForm(section, item) {
  const isOffal = section === 'offals';
  dictionaryDialog.dataset.section = section;
  const action = item ? 'Редактировать' : 'Добавить';
  $('#dictionary-title').textContent = `${action} ${dictionaries[section].label}`;
  $('#dictionary-id').hidden = !item;
  dictionaryForm.elements.id.value = item?.id ?? '';
  dictionaryForm.elements.name.value = item?.name ?? '';
  dictionaryForm.elements.name.maxLength = isOffal ? 55 : 50;
  dictionaryForm.elements.multiple.checked = Boolean(item?.multiple);
  $('#dictionary-multiple').hidden = !isOffal;
  $('#dictionary-form-error').hidden = true;
  dictionaryDialog.showModal();
}

$('#add-dictionary').addEventListener('click', () => openDictionaryForm(page()));

dictionaryForm.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (state.saving || !canViewDictionaries()) return;
  const section = dictionaryDialog.dataset.section;
  const dictionary = dictionaries[section];
  const notice = $('#dictionary-form-error');
  notice.hidden = true;
  const { id, name, multiple } = dictionaryForm.elements;
  const trimmedName = name.value.trim();
  if (!trimmedName) {
    notice.textContent = 'Укажите наименование.';
    notice.hidden = false;
    return;
  }
  const controls = dictionaryForm.querySelectorAll('input, button');
  state.saving = true;
  controls.forEach((control) => { control.disabled = true; });
  try {
    const payload = { name: trimmedName, ...(section === 'offals' && { multiple: multiple.checked }) };
    if (id.value) await dictionary.update({ ...payload, id: Number(id.value) });
    else await dictionary.create(payload);
    dictionaryDialog.close();
    toast(id.value ? 'Изменения сохранены' : 'Запись добавлена');
    await load();
  } catch (error) {
    notice.textContent = error.message;
    notice.hidden = false;
  } finally {
    state.saving = false;
    controls.forEach((control) => { control.disabled = false; });
  }
});

$('#table-container').addEventListener('click', (event) => {
  const button = event.target.closest('[data-action]');
  if (!button) {
    const row = event.target.closest('[data-record-id]');
    if (row) openRecord(Number(row.dataset.recordId));
    return;
  }
  if (button.disabled) return;
  if (button.dataset.action === 'retry') return refreshPage();
  const id = Number(button.dataset.id);
  if (button.dataset.action === 'view') return openRecord(id);
  if (button.dataset.action === 'edit') return openForm(id);
  const section = page();
  const dictionary = dictionaries[section];
  if (dictionary) {
    const item = state[section].find((record) => record.id === id);
    if (!item) return;
    if (button.dataset.action === 'edit-dictionary') return openDictionaryForm(section, item);
    state.deleting = { id, remove: dictionary.remove, refresh: load, message: 'Запись удалена' };
    return showDeleteDialog(`Удалить ${dictionary.label}`, `Вы уверены, что хотите удалить «${item.name}»?`);
  }
  const isUser = button.dataset.action === 'delete-user';
  const record = isUser ? users.items.find((user) => user.Id === id) : state.supplies.find((item) => item.id === id);
  if (!record) return;
  state.deleting = isUser
    ? { id, remove: api.deleteUser, refresh: loadUsers, message: 'Пользователь удалён' }
    : { id, remove: api.remove, refresh: load, message: 'Поставка удалена' };
  const title = isUser ? 'Удалить пользователя' : 'Удалить поставку';
  const description = isUser
    ? `Учётная запись «${record.Login}» и её доступ к CRM будут удалены.`
    : `Поставка #${id} от «${record.commingFrom}» будет удалена. Это действие нельзя отменить.`;
  showDeleteDialog(title, description);
});

$('#add-supply').addEventListener('click', () => openForm());

const saleForm = $('#sale-form');
const saleDialog = $('#sale-dialog');
const saleItems = $('#sale-items');

function updateSaleItemLabels() {
  const rows = saleItems.querySelectorAll('.sale-item');
  rows.forEach((row, index) => {
    const position = index + 1;
    row.querySelector('legend').textContent = `Позиция ${position}`;
    const stock = row.querySelector('.sale-stock');
    stock.id = `sale-stock-${position}`;
    row.querySelector('[name="weight"]').setAttribute('aria-describedby', stock.id);
    const remove = row.querySelector('.remove-sale-item');
    remove.disabled = rows.length === 1;
    remove.setAttribute('aria-label', `Удалить позицию ${position}`);
  });
}

function addSaleItem() {
  const row = $('#sale-item-template').content.firstElementChild.cloneNode(true);
  const supplyField = row.querySelector('[name="supplyId"]');
  supplyField.innerHTML = option('', 'Выберите поставку') + state.supplies
    .filter((item) => remaining(item, state.sales) > 0)
    .map((item) => option(item.id, `#${item.id} · ${item.commingFrom || typeName(item.livestockType)}`))
    .join('');
  supplyField.addEventListener('change', () => {
    const supply = state.supplies.find((item) => item.id === Number(supplyField.value));
    const stock = supply ? remaining(supply, state.sales) : 0;
    row.querySelector('[name="offalId"]').innerHTML = option('', 'Без субпродукта')
      + (supply?.offals ?? []).map(({ offal_id }) => option(offal_id, offalName(offal_id))).join('');
    row.querySelector('[name="weight"]').max = stock || '';
    row.querySelector('.sale-stock').textContent = supply ? `Остаток поставки — ${number(stock)} кг.` : '';
  });
  row.querySelector('.remove-sale-item').addEventListener('click', () => {
    const adjacent = row.nextElementSibling || row.previousElementSibling;
    row.remove();
    updateSaleItemLabels();
    adjacent?.querySelector('[name="supplyId"]').focus();
    $('#sale-error').hidden = true;
  });
  saleItems.append(row);
  updateSaleItemLabels();
  return supplyField;
}

$('#add-sale-item').addEventListener('click', () => addSaleItem().focus());

$('#add-sale').addEventListener('click', () => {
  saleItems.replaceChildren();
  addSaleItem();
  saleForm.elements.date.value = localDate();
  $('#sale-error').hidden = true;
  saleDialog.showModal();
});

saleForm.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (state.saving) return;
  $('#sale-error').hidden = true;
  const controls = saleForm.querySelectorAll('input, select, button');
  try {
    const payload = orderPayload(new FormData(saleForm), state.supplies, state.sales);
    state.saving = true;
    controls.forEach((control) => { control.disabled = true; });
    $('#save-sale').textContent = 'Сохраняем…';
    await api.createOrder(payload);
    saleDialog.close();
    toast('Продажа зарегистрирована');
    await load();
  } catch (error) {
    $('#sale-error').textContent = error.message;
    $('#sale-error').hidden = false;
  } finally {
    state.saving = false;
    controls.forEach((control) => { control.disabled = false; });
    updateSaleItemLabels();
    $('#save-sale').textContent = 'Зарегистрировать продажу';
  }
});

const userForm = $('#user-form');
const userDialog = $('#user-dialog');

$('#add-user').addEventListener('click', () => {
  userForm.reset();
  $('#user-form-error').hidden = true;
  userDialog.showModal();
});
userDialog.addEventListener('close', () => userForm.reset());

userForm.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (state.saving) return;
  const notice = $('#user-form-error');
  notice.hidden = true;
  const data = new FormData(userForm);
  const login = data.get('login').trim();
  const password = data.get('password');
  const controls = userForm.querySelectorAll('input, button');
  try {
    if (!login || [...login].length > 64) throw new Error('Укажите логин длиной от 1 до 64 символов.');
    if (!password || new TextEncoder().encode(password).length > 72) {
      throw new Error('Укажите пароль длиной от 1 до 72 байт.');
    }
    state.saving = true;
    controls.forEach((control) => { control.disabled = true; });
    $('#save-user').textContent = 'Создаём…';
    await api.createUser({ login, password, hasAdminRule: data.has('hasAdminRule') });
    userDialog.close();
    toast('Пользователь создан');
    await loadUsers();
  } catch (error) {
    notice.textContent = error.message;
    notice.hidden = false;
  } finally {
    state.saving = false;
    controls.forEach((control) => { control.disabled = false; });
    $('#save-user').textContent = 'Создать пользователя';
  }
});

$('#refresh').addEventListener('click', refreshPage);
$('#filters').addEventListener('submit', (event) => event.preventDefault());
$('#filters').addEventListener('input', render);
$('#filters').addEventListener('change', render);
$('#filters').addEventListener('reset', () => setTimeout(render, 0));
document.querySelectorAll('.close-dialog').forEach((button) => button.addEventListener('click', () => button.closest('dialog').close()));
['#cancel-delete', '#close-delete'].forEach((selector) => $(selector).addEventListener('click', () => $('#delete-dialog').close()));
document.querySelectorAll('dialog').forEach((dialog) => dialog.addEventListener('cancel', (event) => { if (state.saving) event.preventDefault(); }));
window.addEventListener('hashchange', showPage);
window.addEventListener('beforeunload', (event) => { if (state.saving) event.preventDefault(); });
$('#today').textContent = new Date().toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' });
$('#logout').addEventListener('click', async () => {
  try {
    await api.logout();
    sessionStorage.removeItem('token');
    sessionStorage.removeItem('is_admin');
    location.replace('/login');
  } catch (error) {
    $('#load-error').hidden = false;
    $('#load-error').textContent = error.message;
  }
});

if (sessionStorage.getItem('token')) {
  if (adminRole === null) loadUsers();
  else showPage();
  load();
} else location.replace('/login');
