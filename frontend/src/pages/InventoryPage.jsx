import { useState, useEffect } from 'react';
import { HiPlus, HiPencil, HiAdjustments } from 'react-icons/hi';
import { useInventoryStore } from '../store';
import toast from 'react-hot-toast';

function InventoryPage() {
  const { items, loading, fetchItems, createItem, updateItem, adjustStock } = useInventoryStore();
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showAdjustModal, setShowAdjustModal] = useState(false);
  const [showEditModal, setShowEditModal] = useState(false);
  const [selectedItem, setSelectedItem] = useState(null);
  const [filters, setFilters] = useState({ name: '', sku: '', customer: '' });
  const [form, setForm] = useState({ name: '', sku: '', customer: '' });
  const [adjustForm, setAdjustForm] = useState({ quantity: 0, reason: '' });

  useEffect(() => { fetchItems(); }, []);

  const handleFilter = () => { fetchItems(filters); };

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      await createItem(form);
      toast.success('Item created successfully');
      setShowCreateModal(false);
      setForm({ name: '', sku: '', customer: '' });
      fetchItems(filters);
    } catch (err) {
      toast.error(err.response?.data?.error || 'Failed to create item');
    }
  };

  const handleEdit = async (e) => {
    e.preventDefault();
    try {
      await updateItem(selectedItem.id, form);
      toast.success('Item updated successfully');
      setShowEditModal(false);
      fetchItems(filters);
    } catch (err) {
      toast.error(err.response?.data?.error || 'Failed to update item');
    }
  };

  const handleAdjust = async (e) => {
    e.preventDefault();
    try {
      await adjustStock(selectedItem.id, adjustForm);
      toast.success('Stock adjusted successfully');
      setShowAdjustModal(false);
      fetchItems(filters);
    } catch (err) {
      toast.error(err.response?.data?.error || 'Failed to adjust stock');
    }
  };

  const openEditModal = (item) => {
    setSelectedItem(item);
    setForm({ name: item.name, sku: item.sku, customer: item.customer });
    setShowEditModal(true);
  };

  const openAdjustModal = (item) => {
    setSelectedItem(item);
    setAdjustForm({ quantity: item.physical_stock, reason: '' });
    setShowAdjustModal(true);
  };

  return (
    <div>
      <div className="page-header">
        <div>
          <h2>Inventory</h2>
          <p>Manage your stock items and track quantities</p>
        </div>
        <button className="btn btn-primary" onClick={() => { setForm({ name: '', sku: '', customer: '' }); setShowCreateModal(true); }}>
          <HiPlus /> Add Item
        </button>
      </div>

      {/* Stats */}
      <div className="stats-grid">
        <div className="stat-card accent-1">
          <div className="stat-label">Total Items</div>
          <div className="stat-value">{items?.length || 0}</div>
        </div>
        <div className="stat-card accent-2">
          <div className="stat-label">Total Physical Stock</div>
          <div className="stat-value">{items?.reduce((sum, i) => sum + i.physical_stock, 0) || 0}</div>
        </div>
        <div className="stat-card accent-3">
          <div className="stat-label">Reserved Stock</div>
          <div className="stat-value">{items?.reduce((sum, i) => sum + i.reserved_stock, 0) || 0}</div>
        </div>
        <div className="stat-card accent-4">
          <div className="stat-label">Available Stock</div>
          <div className="stat-value">{items?.reduce((sum, i) => sum + i.available_stock, 0) || 0}</div>
        </div>
      </div>

      {/* Filter */}
      <div className="filter-bar">
        <input className="form-control" placeholder="Filter by name..." value={filters.name} onChange={(e) => setFilters({...filters, name: e.target.value})} />
        <input className="form-control" placeholder="Filter by SKU..." value={filters.sku} onChange={(e) => setFilters({...filters, sku: e.target.value})} />
        <input className="form-control" placeholder="Filter by customer..." value={filters.customer} onChange={(e) => setFilters({...filters, customer: e.target.value})} />
        <button className="btn btn-ghost" onClick={handleFilter}>Search</button>
      </div>

      {/* Table */}
      {loading ? (
        <div className="loading"><div className="spinner"></div></div>
      ) : (
        <div className="table-container">
          <table>
            <thead>
              <tr>
                <th>Name</th>
                <th>SKU</th>
                <th>Customer</th>
                <th>Physical Stock</th>
                <th>Reserved</th>
                <th>Available</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {(!items || items.length === 0) ? (
                <tr><td colSpan="7"><div className="empty-state"><h3>No items found</h3><p>Create your first inventory item</p></div></td></tr>
              ) : items.map((item) => (
                <tr key={item.id}>
                  <td><strong>{item.name}</strong></td>
                  <td><code style={{color: 'var(--accent-info)'}}>{item.sku}</code></td>
                  <td>{item.customer || '-'}</td>
                  <td>{item.physical_stock}</td>
                  <td style={{color: 'var(--accent-warning)'}}>{item.reserved_stock}</td>
                  <td style={{color: 'var(--accent-success)', fontWeight: 600}}>{item.available_stock}</td>
                  <td>
                    <div className="actions-group">
                      <button className="btn btn-ghost btn-sm" onClick={() => openEditModal(item)}><HiPencil /> Edit</button>
                      <button className="btn btn-warning btn-sm" onClick={() => openAdjustModal(item)}><HiAdjustments /> Adjust</button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Create Modal */}
      {showCreateModal && (
        <div className="modal-overlay" onClick={() => setShowCreateModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>Add New Item</h3>
            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label>Name</label>
                <input className="form-control" required value={form.name} onChange={(e) => setForm({...form, name: e.target.value})} placeholder="Item name" />
              </div>
              <div className="form-group">
                <label>SKU</label>
                <input className="form-control" required value={form.sku} onChange={(e) => setForm({...form, sku: e.target.value})} placeholder="SKU-001" />
              </div>
              <div className="form-group">
                <label>Customer</label>
                <input className="form-control" value={form.customer} onChange={(e) => setForm({...form, customer: e.target.value})} placeholder="Customer name" />
              </div>
              <div className="modal-actions">
                <button type="button" className="btn btn-ghost" onClick={() => setShowCreateModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary">Create</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Edit Modal */}
      {showEditModal && (
        <div className="modal-overlay" onClick={() => setShowEditModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>Edit Item</h3>
            <form onSubmit={handleEdit}>
              <div className="form-group">
                <label>Name</label>
                <input className="form-control" required value={form.name} onChange={(e) => setForm({...form, name: e.target.value})} />
              </div>
              <div className="form-group">
                <label>SKU</label>
                <input className="form-control" required value={form.sku} onChange={(e) => setForm({...form, sku: e.target.value})} />
              </div>
              <div className="form-group">
                <label>Customer</label>
                <input className="form-control" value={form.customer} onChange={(e) => setForm({...form, customer: e.target.value})} />
              </div>
              <div className="modal-actions">
                <button type="button" className="btn btn-ghost" onClick={() => setShowEditModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary">Save</button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Adjust Modal */}
      {showAdjustModal && (
        <div className="modal-overlay" onClick={() => setShowAdjustModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>Adjust Stock - {selectedItem?.name}</h3>
            <form onSubmit={handleAdjust}>
              <div className="form-group">
                <label>New Physical Stock Quantity</label>
                <input type="number" className="form-control" required min="0" value={adjustForm.quantity} onChange={(e) => setAdjustForm({...adjustForm, quantity: parseInt(e.target.value)})} />
              </div>
              <div className="form-group">
                <label>Reason</label>
                <input className="form-control" value={adjustForm.reason} onChange={(e) => setAdjustForm({...adjustForm, reason: e.target.value})} placeholder="Reason for adjustment" />
              </div>
              <div className="modal-actions">
                <button type="button" className="btn btn-ghost" onClick={() => setShowAdjustModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-warning">Adjust</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default InventoryPage;
