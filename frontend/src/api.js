export async function request(path, options = {}) {
  const token = sessionStorage.getItem('token');
  let response;
  try {
    response = await fetch(`/api${path}`, {
      ...options,
      headers: { 'Content-Type': 'application/json', ...(token && { Authorization: `Bearer ${token}` }), ...options.headers },
      signal: AbortSignal.timeout(20000),
    });
  } catch {
    throw new Error('Не удалось связаться с сервером. Проверьте соединение и повторите попытку.');
  }
  if (response.status === 401 && location.pathname !== '/login') {
    sessionStorage.removeItem('token');
    sessionStorage.removeItem('is_admin');
    location.replace('/login');
  }
  const body = await response.text();
  let data;
  try { data = body ? JSON.parse(body) : null; } catch {
    if (response.ok) throw new Error('Сервер вернул некорректный формат данных.');
  }
  if (!response.ok) {
    const detail = typeof data === 'string' ? data : data?.message || data?.error;
    const error = new Error(typeof detail === 'string' ? detail : `Сервер вернул ошибку ${response.status}. Попробуйте ещё раз.`);
    error.status = response.status;
    throw error;
  }
  return data;
}

export const api = {
  logout: () => request('/auth/logout', { method: 'POST' }),
  supplies: () => request('/supply'),
  dictionary: () => request('/dictionary'),
  createOffal: (offal) => request('/admin/offal', { method: 'POST', body: JSON.stringify(offal) }),
  updateOffal: (offal) => request(`/admin/offal/${offal.id}`, { method: 'PUT', body: JSON.stringify(offal) }),
  deleteOffal: (id) => request(`/admin/offal/${id}`, { method: 'DELETE' }),
  createLivestockType: (type) => request('/admin/livestockType', { method: 'POST', body: JSON.stringify(type) }),
  updateLivestockType: (type) => request(`/admin/livestockType/${type.id}`, { method: 'PUT', body: JSON.stringify(type) }),
  deleteLivestockType: (id) => request(`/admin/livestockType/${id}`, { method: 'DELETE' }),
  sales: () => request('/sales'),
  createOrder: (order) => request('/sales/create', { method: 'POST', body: JSON.stringify(order) }),
  create: (supply) => request('/supply', { method: 'POST', body: JSON.stringify(supply) }),
  update: (supply) => request(`/supply/${supply.id}`, { method: 'PUT', body: JSON.stringify(supply) }),
  remove: (id) => request(`/supply/${id}`, { method: 'DELETE' }),
  users: () => request('/admin/user'),
  createUser: (credentials) => request('/admin/user', { method: 'POST', body: JSON.stringify(credentials) }),
  deleteUser: (id) => request(`/admin/user/${id}`, { method: 'DELETE' }),
};
