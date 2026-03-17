import { BrowserRouter as Router, Routes, Route, NavLink } from 'react-router-dom';
import { Toaster } from 'react-hot-toast';
import { HiOutlineCube, HiOutlineArrowDown, HiOutlineArrowUp, HiOutlineDocumentReport } from 'react-icons/hi';
import InventoryPage from './pages/InventoryPage';
import StockInPage from './pages/StockInPage';
import StockOutPage from './pages/StockOutPage';
import ReportPage from './pages/ReportPage';

function App() {
  return (
    <Router>
      <Toaster position="top-right" toastOptions={{
        style: { background: '#16213e', color: '#e8e8ff', border: '1px solid #2a2a4a' }
      }} />
      <div className="app-layout">
        <aside className="sidebar">
          <div className="sidebar-logo">
            <h1>Smart Inventory</h1>
            <span>Core Management System</span>
          </div>
          <nav className="sidebar-nav">
            <NavLink to="/" className={({isActive}) => `nav-item ${isActive ? 'active' : ''}`} end>
              <HiOutlineCube /> <span>Inventory</span>
            </NavLink>
            <NavLink to="/stock-in" className={({isActive}) => `nav-item ${isActive ? 'active' : ''}`}>
              <HiOutlineArrowDown /> <span>Stock In</span>
            </NavLink>
            <NavLink to="/stock-out" className={({isActive}) => `nav-item ${isActive ? 'active' : ''}`}>
              <HiOutlineArrowUp /> <span>Stock Out</span>
            </NavLink>
            <NavLink to="/reports" className={({isActive}) => `nav-item ${isActive ? 'active' : ''}`}>
              <HiOutlineDocumentReport /> <span>Reports</span>
            </NavLink>
          </nav>
        </aside>
        <main className="main-content">
          <Routes>
            <Route path="/" element={<InventoryPage />} />
            <Route path="/stock-in" element={<StockInPage />} />
            <Route path="/stock-out" element={<StockOutPage />} />
            <Route path="/reports" element={<ReportPage />} />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;
