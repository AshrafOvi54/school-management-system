import React, { useState, useEffect } from 'react';
import API from './api';
import Dashboard from './Dashboard';
import TeacherDashboard from './TeacherDashboard';
import StudentPortal from './StudentPortal';
import PublicVerify from './PublicVerify';
import { School, Lock, Mail, AlertCircle, ShieldCheck } from 'lucide-react';

function App() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(false);
  const [showVerifyPage, setShowVerifyPage] = useState(false);

  useEffect(() => {
    const savedUser = localStorage.getItem('school_user');
    const token = localStorage.getItem('school_token');
    if (savedUser && token) {
      setUser(JSON.parse(savedUser));
    }
  }, []);

  const handleLogin = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const response = await API.post('/auth/login', { email, password });
      localStorage.setItem('school_token', response.data.token);
      localStorage.setItem('school_user', JSON.stringify(response.data.user));
      setUser(response.data.user);
    } catch (err) {
      setError(err.response?.data?.error || err.message || 'Failed to login.');
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem('school_token');
    localStorage.removeItem('school_user');
    setUser(null);
  };


  if (showVerifyPage) {
    return <PublicVerify onBack={() => setShowVerifyPage(false)} />;
  }

  if (user) {
    if (user.role === 'student') {
      return (
        <StudentPortal 
          user={user} 
          onLogout={handleLogout} 
          onOpenVerify={() => setShowVerifyPage(true)} 
        />
      );
    }
    if (user.role === 'teacher') {
      return (
        <TeacherDashboard 
          user={user} 
          onLogout={handleLogout} 
          onOpenVerify={() => setShowVerifyPage(true)} 
        />
      );
    }
    return (
      <Dashboard 
        user={user} 
        onLogout={handleLogout} 
        onOpenVerify={() => setShowVerifyPage(true)} 
      />
    );
  }

  return (
    <div className="min-h-screen bg-slate-950 flex flex-col items-center justify-center p-4">
      <div className="w-full max-w-md bg-slate-900 border border-slate-800 rounded-3xl shadow-2xl p-8">
        <div className="text-center mb-8">
          <div className="inline-flex p-3.5 bg-indigo-600/20 text-indigo-400 rounded-2xl mb-3">
            <School size={42} />
          </div>
          <h1 className="text-2xl font-bold text-white tracking-wide">
            School Management System
          </h1>
          <p className="text-slate-400 text-sm mt-1">
            Sign in to access your academic portal
          </p>
        </div>

        {error && (
          <div className="mb-6 p-4 bg-red-500/10 border border-red-500/20 rounded-xl flex items-center gap-3 text-red-400 text-sm">
            <AlertCircle size={18} />
            <span>{error}</span>
          </div>
        )}

        <div className="mb-6 bg-slate-950/60 p-3 rounded-2xl border border-slate-800">
          <p className="text-[11px] font-bold text-slate-400 uppercase tracking-wider mb-2 text-center">
            ⚡ Quick Demo Accounts (Click to Fill)
          </p>
          <div className="grid grid-cols-3 gap-2">
            <button
              type="button"
              onClick={() => {
                setEmail('admin@school.com');
                setPassword('secretpassword');
              }}
              className="px-2 py-1.5 bg-indigo-950/60 hover:bg-indigo-900/60 border border-indigo-800/50 rounded-xl text-xs font-semibold text-indigo-300 transition text-center"
            >
              👑 Admin
            </button>
            <button
              type="button"
              onClick={() => {
                setEmail('kamal@school.com');
                setPassword('teacherpass123');
              }}
              className="px-2 py-1.5 bg-purple-950/60 hover:bg-purple-900/60 border border-purple-800/50 rounded-xl text-xs font-semibold text-purple-300 transition text-center"
            >
              👨‍🏫 Teacher
            </button>
            <button
              type="button"
              onClick={() => {
                setEmail('karim@school.com');
                setPassword('studentpass123');
              }}
              className="px-2 py-1.5 bg-emerald-950/60 hover:bg-emerald-900/60 border border-emerald-800/50 rounded-xl text-xs font-semibold text-emerald-300 transition text-center"
            >
              🎓 Student
            </button>
          </div>
        </div>

        <form onSubmit={handleLogin} className="space-y-5">
          <div>
            <label className="block text-slate-300 text-sm font-medium mb-2">Email Address</label>
            <div className="relative">
              <Mail className="absolute left-3.5 top-3.5 text-slate-500" size={18} />
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="name@school.com"
                required
                className="w-full bg-slate-950 border border-slate-800 text-white rounded-xl pl-10 pr-4 py-3 text-sm focus:outline-none focus:border-indigo-500"
              />
            </div>
          </div>

          <div>
            <label className="block text-slate-300 text-sm font-medium mb-2">Password</label>
            <div className="relative">
              <Lock className="absolute left-3.5 top-3.5 text-slate-500" size={18} />
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                required
                className="w-full bg-slate-950 border border-slate-800 text-white rounded-xl pl-10 pr-4 py-3 text-sm focus:outline-none focus:border-indigo-500"
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-indigo-600 hover:bg-indigo-500 text-white font-semibold py-3.5 rounded-xl shadow-lg shadow-indigo-600/30 transition duration-200 flex items-center justify-center gap-2 mt-2 disabled:opacity-50"
          >
            {loading ? 'Signing In...' : 'Sign In'}
          </button>
        </form>

        <div className="mt-6 pt-5 border-t border-slate-800/80 text-center">
          <button
            type="button"
            onClick={() => setShowVerifyPage(true)}
            className="w-full py-2.5 px-4 bg-slate-800/60 hover:bg-slate-800 border border-slate-700/60 rounded-xl inline-flex items-center justify-center gap-2 text-xs text-indigo-400 hover:text-indigo-300 font-semibold transition"
          >
            <ShieldCheck size={17} />
            <span>Verify Student Certificate / Result (Public)</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default App;
