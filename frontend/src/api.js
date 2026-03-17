import axios from 'axios';

const API_BASE = '/api';

const api = axios.create({
  baseURL: API_BASE,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Inventory API
export const inventoryAPI = {
  list: (filters = {}) => {
    const params = new URLSearchParams();
    if (filters.name) params.append('name', filters.name);
    if (filters.sku) params.append('sku', filters.sku);
    if (filters.customer) params.append('customer', filters.customer);
    return api.get(`/inventory?${params.toString()}`);
  },
  getById: (id) => api.get(`/inventory/${id}`),
  create: (data) => api.post('/inventory', data),
  update: (id, data) => api.put(`/inventory/${id}`, data),
  adjustStock: (id, data) => api.put(`/inventory/${id}/adjust`, data),
};

// Stock In API
export const stockInAPI = {
  list: () => api.get('/stock-in'),
  getById: (id) => api.get(`/stock-in/${id}`),
  create: (data) => api.post('/stock-in', data),
  moveToInProgress: (id, notes = '') => api.put(`/stock-in/${id}/progress`, { notes }),
  moveToDone: (id, notes = '') => api.put(`/stock-in/${id}/done`, { notes }),
  cancel: (id, notes = '') => api.put(`/stock-in/${id}/cancel`, { notes }),
};

// Stock Out API
export const stockOutAPI = {
  list: () => api.get('/stock-out'),
  getById: (id) => api.get(`/stock-out/${id}`),
  create: (data) => api.post('/stock-out', data),
  moveToInProgress: (id, notes = '') => api.put(`/stock-out/${id}/progress`, { notes }),
  moveToDone: (id, notes = '') => api.put(`/stock-out/${id}/done`, { notes }),
  cancel: (id, notes = '') => api.put(`/stock-out/${id}/cancel`, { notes }),
};

// Report API
export const reportAPI = {
  stockInReport: () => api.get('/reports/stock-in'),
  stockOutReport: () => api.get('/reports/stock-out'),
  transactionDetail: (id) => api.get(`/reports/transactions/${id}`),
};

export default api;
