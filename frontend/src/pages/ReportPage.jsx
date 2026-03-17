import { useState, useEffect } from 'react';
import { HiDocumentReport, HiEye } from 'react-icons/hi';
import { useReportStore } from '../store';
import toast from 'react-hot-toast';

function ReportPage() {
  const { stockInReports, stockOutReports, loading, fetchStockInReports, fetchStockOutReports, fetchTransactionDetail } = useReportStore();
  const [activeTab, setActiveTab] = useState('stock-in');
  const [selectedDetail, setSelectedDetail] = useState(null);
  const [showDetail, setShowDetail] = useState(false);

  useEffect(() => {
    fetchStockInReports();
    fetchStockOutReports();
  }, []);

  const viewDetail = async (id) => {
    try {
      const res = await fetchTransactionDetail(id);
      setSelectedDetail(res.data);
      setShowDetail(true);
    } catch (err) {
      toast.error('Failed to load transaction detail');
    }
  };

  const formatDate = (d) => new Date(d).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });

  const reports = activeTab === 'stock-in' ? stockInReports : stockOutReports;

  return (
    <div>
      <div className="page-header">
        <div>
          <h2>Reports</h2>
          <p>Transaction reports for completed (DONE) stock operations</p>
        </div>
      </div>

      {/* Tabs */}
      <div style={{display: 'flex', gap: 8, marginBottom: 24}}>
        <button className={`btn ${activeTab === 'stock-in' ? 'btn-primary' : 'btn-ghost'}`} onClick={() => setActiveTab('stock-in')}>
          <HiDocumentReport /> Stock In Report
        </button>
        <button className={`btn ${activeTab === 'stock-out' ? 'btn-primary' : 'btn-ghost'}`} onClick={() => setActiveTab('stock-out')}>
          <HiDocumentReport /> Stock Out Report
        </button>
      </div>

      {/* Stats */}
      <div className="stats-grid">
        <div className="stat-card accent-2">
          <div className="stat-label">Completed Transactions</div>
          <div className="stat-value">{reports?.length || 0}</div>
        </div>
        <div className="stat-card accent-1">
          <div className="stat-label">Total Quantity</div>
          <div className="stat-value">{reports?.reduce((sum, r) => sum + r.quantity, 0) || 0}</div>
        </div>
      </div>

      {loading ? (
        <div className="loading"><div className="spinner"></div></div>
      ) : (
        <div className="table-container">
          <table>
            <thead>
              <tr>
                <th>Type</th>
                <th>Item</th>
                <th>SKU</th>
                <th>Qty</th>
                <th>Status</th>
                <th>Completed At</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {(!reports || reports.length === 0) ? (
                <tr><td colSpan="7"><div className="empty-state"><h3>No completed transactions</h3><p>Reports appear when transactions reach DONE status</p></div></td></tr>
              ) : reports.map((rpt) => (
                <tr key={rpt.id}>
                  <td><span className={`badge ${rpt.type === 'STOCK_IN' ? 'badge-created' : 'badge-draft'}`}>{rpt.type}</span></td>
                  <td><strong>{rpt.item_name}</strong></td>
                  <td><code style={{color: 'var(--accent-info)'}}>{rpt.item_sku}</code></td>
                  <td style={{fontWeight: 600}}>{rpt.quantity}</td>
                  <td><span className="badge badge-done">{rpt.status}</span></td>
                  <td style={{fontSize: 12, color: 'var(--text-muted)'}}>{formatDate(rpt.updated_at)}</td>
                  <td>
                    <button className="btn btn-ghost btn-sm" onClick={() => viewDetail(rpt.id)}>
                      <HiEye /> Detail
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Detail Modal */}
      {showDetail && selectedDetail && (
        <div className="modal-overlay" onClick={() => setShowDetail(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()} style={{maxWidth: 600}}>
            <h3>Transaction Detail</h3>
            <div style={{marginBottom: 20}}>
              <div style={{display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginBottom: 16}}>
                <div>
                  <div style={{fontSize: 12, color: 'var(--text-muted)', marginBottom: 4}}>TYPE</div>
                  <span className={`badge ${selectedDetail.type === 'STOCK_IN' ? 'badge-created' : 'badge-draft'}`}>{selectedDetail.type}</span>
                </div>
                <div>
                  <div style={{fontSize: 12, color: 'var(--text-muted)', marginBottom: 4}}>STATUS</div>
                  <span className="badge badge-done">{selectedDetail.status}</span>
                </div>
                <div>
                  <div style={{fontSize: 12, color: 'var(--text-muted)', marginBottom: 4}}>ITEM</div>
                  <div>{selectedDetail.item_name} ({selectedDetail.item_sku})</div>
                </div>
                <div>
                  <div style={{fontSize: 12, color: 'var(--text-muted)', marginBottom: 4}}>QUANTITY</div>
                  <div style={{fontWeight: 700, fontSize: 20}}>{selectedDetail.quantity}</div>
                </div>
              </div>
              
              {/* Transaction Logs */}
              {selectedDetail.logs && selectedDetail.logs.length > 0 && (
                <div>
                  <h4 style={{marginBottom: 12, fontSize: 14, color: 'var(--text-secondary)'}}>TRANSACTION HISTORY</h4>
                  <div className="timeline">
                    {selectedDetail.logs.map((log, idx) => (
                      <div key={idx} className="timeline-item">
                        <div className="time">{formatDate(log.created_at)}</div>
                        <div className="content">
                          <span className={`badge badge-${log.from_status ? log.from_status.toLowerCase().replace('_', '-') : 'created'}`} style={{marginRight: 8}}>{log.from_status || 'START'}</span>
                          → <span className={`badge badge-${log.to_status.toLowerCase().replace('_', '-')}`} style={{marginLeft: 8}}>{log.to_status}</span>
                          {log.notes && <div style={{marginTop: 4, fontSize: 12, color: 'var(--text-muted)'}}>{log.notes}</div>}
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
            <div className="modal-actions">
              <button className="btn btn-ghost" onClick={() => setShowDetail(false)}>Close</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default ReportPage;
