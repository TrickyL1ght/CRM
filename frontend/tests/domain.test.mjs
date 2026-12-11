import test from 'node:test';
import assert from 'node:assert/strict';
import { filterSupplies, remaining, supplyPayload, orderPayload, escapeHTML } from '../src/domain.js';

const types = [{ id: 1, name: 'Бык' }, { id: 2, name: 'Корова' }];
const supplies = [
  { id: 1, commingFrom: 'Агроферма', livestockType: 1, dateOfReceipt: 1793700000, weight: 500, offals: [{ offal_id: 2, quantity: 3 }] },
  { id: 2, commingFrom: 'Север', livestockType: 2, dateOfReceipt: 1793786400, weight: 700 },
];

test('Поиск без учёта регистра, вид сырья и даты работают вместе', () => {
  assert.deepEqual(filterSupplies(supplies, { query: '  АГРО  ', type: '1', from: '2026-11-03', to: '2026-11-03' }, types).map((s) => s.id), [1]);
  assert.deepEqual(filterSupplies(supplies, { query: 'БЫК' }, types).map((s) => s.id), [1]);
  assert.deepEqual(filterSupplies(supplies, { type: '3' }, types), []);
  assert.deepEqual(filterSupplies(supplies, {}, types).map((s) => s.id), [2, 1]);
});

test('Остаток учитывает только продажи соответствующей поставки', () => {
  assert.equal(remaining(supplies[0], [{ supplyId: 1, weight: 80 }, { supplyId: 1, weight: 20 }, { supplyId: 2, weight: 300 }]), 400);
  assert.equal(remaining(supplies[0], []), 500);
});

function form(weight = '500') {
  const result = new FormData();
  for (const [key, value] of Object.entries({ weight, commingFrom: '  Агроферма  ', livestockType: '1', dateOfReceipt: '2026-11-04', offals: '2' })) result.set(key, value);
  return result;
}

test('Поставка отправляется с числовым ID вида сырья без изменений связанных продаж', () => {
  const sale = [{ sales_id: 7, supplyId: 1, weight: 10, date: 1793786400 }];
  const payload = supplyPayload(form(), [{ id: 2, name: 'Печень' }, { id: 3, name: 'Хвосты' }], { id: 1, sale });
  assert.equal(payload.id, 1);
  assert.equal(payload.commingFrom, 'Агроферма');
  assert.equal(payload.weight, 500);
  assert.equal(payload.livestockType, 1);
  assert.ok(payload.dateOfReceipt > 1e9 && payload.dateOfReceipt < 1e10);
  assert.deepEqual(payload.offals, [{ offal_id: 2, quantity: 1 }]);
  assert.equal('sale' in payload, false);
  assert.equal('id' in supplyPayload(form(), [], null), false);
});

test('Количество выбранных субпродуктов передаётся при создании и редактировании поставки', () => {
  const items = [{ id: 2, name: 'Печень', multiple: true }, { id: 3, name: 'Язык', multiple: true }];
  const input = form();
  input.set('offalQuantity:2', '1');
  input.set('offalQuantity:3', '4');
  assert.deepEqual(supplyPayload(input, items).offals, [{ offal_id: 2, quantity: 1 }]);
  input.set('offalQuantity:2', '3');
  assert.deepEqual(supplyPayload(input, items).offals, [{ offal_id: 2, quantity: 3 }]);
  assert.deepEqual(supplyPayload(input, items, supplies[0]).offals, [{ offal_id: 2, quantity: 3 }]);
  for (const invalid of ['', '0', '1.5', '2147483648']) {
    input.set('offalQuantity:2', invalid);
    assert.throws(() => supplyPayload(input, items), /Укажите целое количество/);
    assert.throws(() => supplyPayload(input, items, supplies[0]), /Укажите целое количество/);
  }
  assert.deepEqual(supplyPayload(input, [{ id: 2, name: 'Печень' }], supplies[0]).offals, [{ offal_id: 2, quantity: 3 }]);
});

test('Заказ содержит продажу по выбранной поставке и учитывает её остаток', () => {
  const input = new FormData();
  for (const [key, value] of Object.entries({ supplyId: '1', offalId: '2', weight: '20', date: '2026-11-04' })) input.set(key, value);
  const sales = [{ supplyId: 1, weight: 480 }];
  const { sales: [sale] } = orderPayload(input, supplies, sales);
  assert.deepEqual(sale, { supplyId: 1, livestockType: 1, offalId: 2, weight: 20, date: new Date('2026-11-04T12:00:00').getTime() / 1000 });
  input.set('offalId', '');
  assert.equal(orderPayload(input, supplies, sales).sales[0].offalId, 0);
  input.set('weight', '21');
  assert.throws(() => orderPayload(input, supplies, sales), /превышает остаток/);
  input.set('offalId', '99');
  assert.throws(() => orderPayload(input, supplies, sales), /субпродукт/);
});

test('Один заказ объединяет разные поставки и суммирует вес позиций с одной поставки', () => {
  const form = new FormData();
  form.set('date', '2026-11-04');
  const sales = [{ supplyId: 1, weight: 480 }];
  for (const [supplyId, offalId, weight] of [['1', '2', '15'], ['2', '', '40']]) {
    form.append('supplyId', supplyId);
    form.append('offalId', offalId);
    form.append('weight', weight);
  }
  const order = orderPayload(form, supplies, sales);
  assert.deepEqual(order.sales.map(({ supplyId, livestockType, offalId, weight }) => [supplyId, livestockType, offalId, weight]), [
    [1, 1, 2, 15], [2, 2, 0, 40],
  ]);
  assert.equal(order.sales[0].date, order.sales[1].date);
  form.append('supplyId', '1');
  form.append('offalId', '');
  form.append('weight', '6');
  assert.throws(() => orderPayload(form, supplies, sales), /Позиция 3.*доступно 5 кг/);
});

test('Некорректный вес и пустой поставщик не отправляются', () => {
  for (const weight of ['0', '-1', '0.5', 'NaN', '2147483648']) assert.throws(() => supplyPayload(form(weight), []));
  const input = form();
  input.set('commingFrom', '   ');
  assert.throws(() => supplyPayload(input, []));
});

test('Данные из API экранируются перед вставкой в HTML', () => {
  assert.equal(escapeHTML('<img src=x onerror="alert(1)">'), '&lt;img src=x onerror=&quot;alert(1)&quot;&gt;');
});
