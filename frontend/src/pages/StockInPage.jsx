import { useState, useEffect } from 'react';
import { HiPlus, HiArrowRight, HiCheck, HiX } from 'react-icons/hi';
import { useStockInStore, useInventoryStore } from '../store';
import toast from 'react-hot-toast';

function StockInPage() {
  const { items, loading, fetchItems, create, moveToInProgress, moveToDone, cancel } = useStockInStore();
  const { items: inventoryItems, fetchItems: fetchInventory } = useInventoryStore();
  const [showModal, setShowModal] = useState(false);
  const [form, setForm] = useState({ inventory_id: '', quantity: 1, notes: '' });

  useEffect(() => { fetchItems(); fetchInventory(); }, []);

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      await create(form);
      toast.success('Stock In created');
      setShowModal(false);
      setForm({ inventory_id: '', quantity: 1, notes: '' });
      fetchItems();
    } catch (err) {
      toast.error(err.response?.data?.error || 'Failed to create');
    }
  };

  const handleAction = async (action, id, label) => {
    try {
      await action(id, '');
      toast.success(label);
      fetchItems();
      fetchInventory();
    } catch (err) {
      toast.error(err.response?.data?.error || 'Action failed');
    }
  };

  const getStatusBadge = (status) => {
    const map = {
      'CREATED': 'badge-created', 'IN_PROGRESS': 'badge-in-progress',
      'DONE': 'badge-done', 'CANCELLED': 'badge-cancelled'
    };
    return <span className={`badge ${map[status] || ''}`}>{status}</span>;
  };

  const formatDate = (d) => new Date(d).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

  return (
    <div>
      <div className="page-header">
        <div>
          <h2>Stock In (Barang Masuk)</h2>
          <p>Manage incoming stock — CREATED → IN_PROGRESS → DONE</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
          <HiPlus /> New Stock In
        </button>
      </div>

      {loading ? (
        <div className="loading"><div className="spinner"></div></div>
      ) : (
        <div className="table-container">
          <table>
            <thead>
              <tr>
                <th>Item</th>
                <th>SKU</th>
                <th>Qty</th>
                <th>Status</th>
                <th>Notes</th>
                <th>Created</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {(!items || items.length === 0) ? (
                <tr><td colSpan="7"><div className="empty-state"><h3>No stock in records</h3></div></td></tr>
              ) : items.map((item) => (
                <tr key={item.id}>
                  <td><strong>{item.item_name}</strong></td>
                  <td><code style={{color: 'var(--accent-info)'}}>{item.item_sku}</code></td>
                  <td style={{fontWeight: 600}}>{item.quantity}</td>
                  <td>{getStatusBadge(item.status)}</td>
                  <td style={{color: 'var(--text-secondary)', maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis'}}>{item.notes || '-'}</td>
                  <td style={{fontSize: 12, color: 'var(--text-muted)'}}>{formatDate(item.created_at)}</td>
                  <td>
                    <div className="actions-group">
                      {item.status === 'CREATED' && (
                        <button className="btn btn-warning btn-sm" onClick={() => handleAction(moveToInProgress, item.id, 'Moved to In Progress')}>
                          <HiArrowRight /> Progress
                        </button>
                      )}
                      {item.status === 'IN_PROGRESS' && (
                        <button className="btn btn-success btn-sm" onClick={() => handleAction(moveToDone, item.id, 'Completed! Stock added to inventory')}>
                          <HiCheck /> Done
                        </button>
                      )}
                      {item.status !== 'DONE' && item.status !== 'CANCELLED' && (
                        <button className="btn btn-danger btn-sm" onClick={() => handleAction(cancel, item.id, 'Cancelled')}>
                          <HiX /> Cancel
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {showModal && (
        <div className="modal-overlay" onClick={() => setShowModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <h3>Create Stock In</h3>
            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label>Select Item</label>
                <select className="form-control" required value={form.inventory_id} onChange={(e) => setForm({...form, inventory_id: e.target.value})}>
                  <option value="">-- Select Item --</option>
                  {inventoryItems?.map((inv) => (
                    <option key={inv.id} value={inv.id}>{inv.name} ({inv.sku})</option>
                  ))}
                </select>
              </div>
              <div className="form-group">
                <label>Quantity</label>
                <input type="number" className="form-control" required min="1" value={form.quantity} onChange={(e) => setForm({...form, quantity: parseInt(e.target.value)})} />
              </div>
              <div className="form-group">
                <label>Notes</label>
                <input className="form-control" value={form.notes} onChange={(e) => setForm({...form, notes: e.target.value})} placeholder="Optional notes" />
              </div>
              <div className="modal-actions">
                <button type="button" className="btn btn-ghost" onClick={() => setShowModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary">Create</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default StockInPage;
