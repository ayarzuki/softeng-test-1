import { useState, useEffect } from 'react';
import { HiPlus, HiArrowRight, HiCheck, HiX } from 'react-icons/hi';
import { useStockOutStore, useInventoryStore } from '../store';
import toast from 'react-hot-toast';

function StockOutPage() {
  const { items, loading, fetchItems, create, moveToInProgress, moveToDone, cancel } = useStockOutStore();
  const { items: inventoryItems, fetchItems: fetchInventory } = useInventoryStore();
  const [showModal, setShowModal] = useState(false);
  const [form, setForm] = useState({ inventory_id: '', quantity: 1, notes: '' });

  useEffect(() => { fetchItems(); fetchInventory(); }, []);

  const handleCreate = async (e) => {
    e.preventDefault();
    try {
      await create(form);
      toast.success('Stock Out created (DRAFT) — stock reserved');
      setShowModal(false);
      setForm({ inventory_id: '', quantity: 1, notes: '' });
      fetchItems();
      fetchInventory();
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
      'DRAFT': 'badge-draft', 'ALLOCATED': 'badge-allocated',
      'IN_PROGRESS': 'badge-in-progress', 'DONE': 'badge-done', 'CANCELLED': 'badge-cancelled'
    };
    return <span className={`badge ${map[status] || ''}`}>{status}</span>;
  };

  const formatDate = (d) => new Date(d).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

  const selectedInv = inventoryItems?.find(i => i.id === form.inventory_id);

  return (
    <div>
      <div className="page-header">
        <div>
          <h2>Stock Out (Barang Keluar)</h2>
          <p>Two-Phase Commitment: DRAFT (Allocation) → IN_PROGRESS → DONE</p>
        </div>
        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
          <HiPlus /> New Stock Out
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
                <tr><td colSpan="7"><div className="empty-state"><h3>No stock out records</h3></div></td></tr>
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
                      {(item.status === 'DRAFT' || item.status === 'ALLOCATED') && (
                        <button className="btn btn-warning btn-sm" onClick={() => handleAction(moveToInProgress, item.id, 'Moved to In Progress')}>
                          <HiArrowRight /> Progress
                        </button>
                      )}
                      {item.status === 'IN_PROGRESS' && (
                        <button className="btn btn-success btn-sm" onClick={() => handleAction(moveToDone, item.id, 'Completed! Stock deducted from inventory')}>
                          <HiCheck /> Done
                        </button>
                      )}
                      {item.status !== 'DONE' && item.status !== 'CANCELLED' && (
                        <button className="btn btn-danger btn-sm" onClick={() => handleAction(cancel, item.id, 'Cancelled — reserved stock released')}>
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
            <h3>Create Stock Out (Two-Phase Commit)</h3>
            <p style={{color: 'var(--text-muted)', fontSize: 13, marginBottom: 20}}>Stage 1: Stock will be reserved (DRAFT). Available stock must be sufficient.</p>
            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label>Select Item</label>
                <select className="form-control" required value={form.inventory_id} onChange={(e) => setForm({...form, inventory_id: e.target.value})}>
                  <option value="">-- Select Item --</option>
                  {inventoryItems?.map((inv) => (
                    <option key={inv.id} value={inv.id}>{inv.name} ({inv.sku}) — Available: {inv.available_stock}</option>
                  ))}
                </select>
              </div>
              {selectedInv && (
                <div style={{background: 'var(--bg-secondary)', padding: 12, borderRadius: 8, marginBottom: 16, fontSize: 13}}>
                  <div>Physical: <strong>{selectedInv.physical_stock}</strong> | Reserved: <strong>{selectedInv.reserved_stock}</strong> | Available: <strong style={{color: 'var(--accent-success)'}}>{selectedInv.available_stock}</strong></div>
                </div>
              )}
              <div className="form-group">
                <label>Quantity</label>
                <input type="number" className="form-control" required min="1" max={selectedInv?.available_stock || 999999} value={form.quantity} onChange={(e) => setForm({...form, quantity: parseInt(e.target.value)})} />
              </div>
              <div className="form-group">
                <label>Notes</label>
                <input className="form-control" value={form.notes} onChange={(e) => setForm({...form, notes: e.target.value})} placeholder="Optional notes" />
              </div>
              <div className="modal-actions">
                <button type="button" className="btn btn-ghost" onClick={() => setShowModal(false)}>Cancel</button>
                <button type="submit" className="btn btn-primary">Create Draft</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}

export default StockOutPage;
