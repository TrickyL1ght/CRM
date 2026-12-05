export const livestockName = (id, types) => types.find((type) => type.id === id)?.name
  || (id ? `Вид #${id}` : 'Не указан');
export const number = (value) => new Intl.NumberFormat('ru-RU').format(value);
export const date = (timestamp) => timestamp
  ? new Date(timestamp * 1000).toLocaleDateString('ru-RU') : '—';
export const escapeHTML = (value) => String(value ?? '').replace(/[&<>"']/g, (char) => ({
  '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
})[char]);

export function remaining(supply, sales) {
  return (supply.weight ?? 0) - sales.filter((sale) => sale.supplyId === supply.id)
    .reduce((sum, sale) => sum + sale.weight, 0);
}

export function filterSupplies(supplies, { query = '', type = '', from = '', to = '' }, types) {
  const search = query.trim().toLocaleLowerCase('ru');
  return supplies.filter((supply) => {
    const text = `${supply.id} ${supply.commingFrom || ''} ${livestockName(supply.livestockType, types)}`.toLocaleLowerCase('ru');
    const received = Number(supply.dateOfReceipt) * 1000;
    return (!search || text.includes(search)) && (!type || supply.livestockType === Number(type))
      && (!from || received >= new Date(`${from}T00:00:00`).getTime())
      && (!to || received <= new Date(`${to}T23:59:59.999`).getTime());
  }).sort((a, b) => b.dateOfReceipt - a.dateOfReceipt || b.id - a.id);
}

const timestampAtNoon = (value) => Math.floor(new Date(`${value}T12:00:00`).getTime() / 1000);

export function supplyPayload(form, offals, existing) {
  const weight = Number(form.get('weight'));
  const timestamp = timestampAtNoon(form.get('dateOfReceipt'));
  const supplier = String(form.get('commingFrom') || '').trim();
  const type = Number(form.get('livestockType'));
  if (!supplier || supplier.length > 255) throw new Error('Укажите поставщика длиной от 1 до 255 символов.');
  if (!Number.isSafeInteger(type) || type < 1) throw new Error('Выберите вид сырья.');
  if (!Number.isSafeInteger(weight) || weight < 1 || weight > 2147483647) {
    throw new Error('Вес должен быть целым числом от 1 до 2 147 483 647 кг.');
  }
  if (!Number.isFinite(timestamp) || timestamp <= 0) throw new Error('Укажите корректную дату поступления.');
  const selected = new Set(form.getAll('offals').map(Number));
  const selectedOffals = offals.filter((offal) => selected.has(offal.id));
  for (const offal of selectedOffals) {
    if (existing || offal.multiple !== true) continue;
    const quantity = Number(form.get(`offalQuantity:${offal.id}`));
    if (!Number.isInteger(quantity) || quantity < 1 || quantity > 2147483647) {
      throw new Error(`Укажите целое количество для «${offal.name}» от 1 до 2 147 483 647.`);
    }
    if (quantity > 1) {
      throw new Error(`Для «${offal.name}» указано ${number(quantity)} шт. API пока сохраняет только одну единицу на субпродукт.`);
    }
  }
  return {
    ...(existing ? { id: existing.id } : {}),
    livestockType: type, dateOfReceipt: timestamp, commingFrom: supplier, weight,
    offals: selectedOffals,
  };
}

export function orderPayload(form, supplies, sales) {
  const date = timestampAtNoon(form.get('date'));
  if (!Number.isFinite(date) || date <= 0) throw new Error('Укажите корректную дату продажи.');
  const supplyIds = form.getAll('supplyId');
  const offalIds = form.getAll('offalId');
  const weights = form.getAll('weight');
  if (!supplyIds.length || offalIds.length !== supplyIds.length || weights.length !== supplyIds.length) {
    throw new Error('Добавьте и заполните хотя бы одну позицию продажи.');
  }
  const availableBySupply = new Map();
  const items = supplyIds.map((id, index) => {
    const position = index + 1;
    const supply = supplies.find((item) => item.id === Number(id));
    if (!supply) throw new Error(`Позиция ${position} — выберите поставку.`);
    const offalId = Number(offalIds[index]);
    if (offalId !== 0 && !supply.offals?.some((offal) => offal.id === offalId)) {
      throw new Error(`Позиция ${position} — выберите субпродукт из этой поставки.`);
    }
    const weight = Number(weights[index]);
    if (!Number.isSafeInteger(weight) || weight < 1 || weight > 2147483647) {
      throw new Error(`Позиция ${position} — укажите допустимый целый вес.`);
    }
    const available = availableBySupply.get(supply.id) ?? remaining(supply, sales);
    if (weight > available) {
      throw new Error(`Позиция ${position} превышает остаток поставки № ${supply.id}. С учётом предыдущих позиций доступно ${number(Math.max(0, available))} кг.`);
    }
    availableBySupply.set(supply.id, available - weight);
    return { supplyId: supply.id, livestockType: supply.livestockType, offalId, weight, date };
  });
  return { sales: items };
}
