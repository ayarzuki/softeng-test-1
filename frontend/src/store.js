import { create } from 'zustand';
import { inventoryAPI, stockInAPI, stockOutAPI, reportAPI } from './api';

export const useInventoryStore = create((set) => ({
  items: [],
  loading: false,
  error: null,

  fetchItems: async (filters = {}) => {
    set({ loading: true, error: null });
    try {
      const res = await inventoryAPI.list(filters);
      set({ items: res.data.data || [], loading: false });
    } catch (err) {
      set({ error: err.message, loading: false });
    }
  },

  createItem: async (data) => {
    const res = await inventoryAPI.create(data);
    return res.data;
  },

  updateItem: async (id, data) => {
    const res = await inventoryAPI.update(id, data);
    return res.data;
  },

  adjustStock: async (id, data) => {
    const res = await inventoryAPI.adjustStock(id, data);
    return res.data;
  },
}));

export const useStockInStore = create((set) => ({
  items: [],
  loading: false,
  error: null,

  fetchItems: async () => {
    set({ loading: true, error: null });
    try {
      const res = await stockInAPI.list();
      set({ items: res.data.data || [], loading: false });
    } catch (err) {
      set({ error: err.message, loading: false });
    }
  },

  create: async (data) => {
    const res = await stockInAPI.create(data);
    return res.data;
  },

  moveToInProgress: async (id, notes) => {
    const res = await stockInAPI.moveToInProgress(id, notes);
    return res.data;
  },

  moveToDone: async (id, notes) => {
    const res = await stockInAPI.moveToDone(id, notes);
    return res.data;
  },

  cancel: async (id, notes) => {
    const res = await stockInAPI.cancel(id, notes);
    return res.data;
  },
}));

export const useStockOutStore = create((set) => ({
  items: [],
  loading: false,
  error: null,

  fetchItems: async () => {
    set({ loading: true, error: null });
    try {
      const res = await stockOutAPI.list();
      set({ items: res.data.data || [], loading: false });
    } catch (err) {
      set({ error: err.message, loading: false });
    }
  },

  create: async (data) => {
    const res = await stockOutAPI.create(data);
    return res.data;
  },

  moveToInProgress: async (id, notes) => {
    const res = await stockOutAPI.moveToInProgress(id, notes);
    return res.data;
  },

  moveToDone: async (id, notes) => {
    const res = await stockOutAPI.moveToDone(id, notes);
    return res.data;
  },

  cancel: async (id, notes) => {
    const res = await stockOutAPI.cancel(id, notes);
    return res.data;
  },
}));

export const useReportStore = create((set) => ({
  stockInReports: [],
  stockOutReports: [],
  loading: false,
  error: null,

  fetchStockInReports: async () => {
    set({ loading: true, error: null });
    try {
      const res = await reportAPI.stockInReport();
      set({ stockInReports: res.data.data || [], loading: false });
    } catch (err) {
      set({ error: err.message, loading: false });
    }
  },

  fetchStockOutReports: async () => {
    set({ loading: true, error: null });
    try {
      const res = await reportAPI.stockOutReport();
      set({ stockOutReports: res.data.data || [], loading: false });
    } catch (err) {
      set({ error: err.message, loading: false });
    }
  },

  fetchTransactionDetail: async (id) => {
    const res = await reportAPI.transactionDetail(id);
    return res.data;
  },
}));
