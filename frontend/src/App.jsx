import { useEffect, useState } from 'react';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import HomePage from './pages/HomePage';
import LoginPage from './pages/LoginPage';
import AdmissionPage from './pages/AdmissionPage';
import VerifyPage from './pages/VerifyPage';
import AdminPortal from './pages/AdminPortal';
import TeacherPortal from './pages/TeacherPortal';
import StudentPortal from './pages/StudentPortal';

// localStorage থেকে ইউজার পড়া (সাধারণ ফাংশন — কোনো Context API ছাড়াই)
function getStoredUser() {
  try {
    const token = localStorage.getItem('school_token');
    const raw = localStorage.getItem('school_user');
    return token && raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export default function App() {
  const [user, setUser] = useState(getStoredUser);
  // ডিফল্ট Light Mode (darkMode = false); localStorage থেকে আগের পছন্দ পড়া
  const [darkMode, setDarkMode] = useState(() => localStorage.getItem('school_theme') === 'dark');

  // html এলিমেন্টে .dark ক্লাস যোগ বা সরানো
  useEffect(() => {
    document.documentElement.classList.toggle('dark', darkMode);
    localStorage.setItem('school_theme', darkMode ? 'dark' : 'light');
  }, [darkMode]);

  const handleLogout = () => {
    localStorage.removeItem('school_token');
    localStorage.removeItem('school_user');
    setUser(null);
  };

  const sharedProps = {
    user,
    onLogin: setUser,
    onLogout: handleLogout,
    darkMode,
    onToggleTheme: () => setDarkMode((d) => !d),
  };

  const requireRole = (role, element) => {
    if (!user) return <Navigate to="/login" replace />;
    if (user.role !== role) return <Navigate to={`/${user.role}`} replace />;
    return element;
  };

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<HomePage {...sharedProps} />} />
        <Route path="/login" element={<LoginPage {...sharedProps} />} />
        <Route path="/admission" element={<AdmissionPage {...sharedProps} />} />
        <Route path="/verify" element={<VerifyPage {...sharedProps} />} />
        <Route path="/verify/:hash" element={<VerifyPage {...sharedProps} />} />

        <Route path="/admin" element={requireRole('admin', <AdminPortal {...sharedProps} />)} />
        <Route path="/teacher" element={requireRole('teacher', <TeacherPortal {...sharedProps} />)} />
        <Route path="/student" element={requireRole('student', <StudentPortal {...sharedProps} />)} />

        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
