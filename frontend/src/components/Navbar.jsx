import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { School, Sun, Moon, PhoneCall, ShieldCheck, LogOut, KeyRound, X } from 'lucide-react';
import API from '../api';
import { AlertBox } from './CommonUI';

export default function Navbar({ user, onLogout, darkMode, onToggleTheme, schoolName = 'Sunrise Model High School', onOpenHelpline }) {
  const navigate = useNavigate();
  const [pwOpen, setPwOpen] = useState(false);
  const [pwForm, setPwForm] = useState({ current_password: '', new_password: '' });
  const [pwMsg, setPwMsg] = useState({ type: 'success', text: '' });

  const portalLink = user
    ? user.role === 'admin'
      ? '/admin'
      : user.role === 'teacher'
      ? '/teacher'
      : '/student'
    : '/login';

  const handleChangePassword = async (e) => {
    e.preventDefault();
    setPwMsg({ type: 'success', text: '' });
    try {
      const res = await API.put('/auth/change-password', pwForm);
      setPwMsg({ type: 'success', text: res.data.message });
      setPwForm({ current_password: '', new_password: '' });
    } catch (err) {
      setPwMsg({ type: 'error', text: err.response?.data?.error || 'Failed to update password' });
    }
  };

  return (
    <>
      <header className="print:hidden sticky top-0 z-40 bg-white/95 dark:bg-slate-900/95 backdrop-blur border-b border-slate-200 dark:border-slate-800">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 py-3 flex flex-wrap items-center justify-between gap-3">
          <Link to="/" className="flex items-center gap-2.5">
            <div className="p-2 bg-indigo-50 text-indigo-600 dark:bg-indigo-600/20 dark:text-indigo-400 rounded-lg">
              <School size={22} />
            </div>
            <div>
              <span className="font-bold text-slate-900 dark:text-white text-sm sm:text-base block leading-tight">
                {schoolName}
              </span>
              <span className="text-[11px] text-slate-500 dark:text-slate-400 hidden sm:block">
                Classes 1–10 Academic Portal
              </span>
            </div>
          </Link>

          <div className="flex flex-wrap items-center gap-2 text-xs">
            <button
              type="button"
              onClick={onToggleTheme}
              title={darkMode ? 'Switch to Light Mode' : 'Switch to Dark Mode'}
              className="px-2.5 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 flex items-center gap-1.5 font-medium transition"
            >
              {darkMode ? <Sun size={15} className="text-amber-400" /> : <Moon size={15} className="text-indigo-600" />}
              <span className="hidden sm:inline">{darkMode ? 'Light' : 'Dark'}</span>
            </button>

            {onOpenHelpline && (
              <button
                type="button"
                onClick={onOpenHelpline}
                className="px-3 py-2 rounded-lg border border-emerald-200 dark:border-emerald-700/50 bg-emerald-50 hover:bg-emerald-100 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 font-semibold flex items-center gap-1.5"
              >
                <PhoneCall size={14} />
                <span className="hidden sm:inline">Helpline</span>
              </button>
            )}

            <Link
              to="/verify"
              className="px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 font-semibold flex items-center gap-1.5"
            >
              <ShieldCheck size={14} className="text-indigo-600 dark:text-indigo-400" />
              <span className="hidden sm:inline">Verify Result</span>
            </Link>

            {user ? (
              <>
                <Link
                  to={portalLink}
                  className="px-3 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white font-semibold"
                >
                  {user.role.toUpperCase()} Portal
                </Link>
                <button
                  type="button"
                  onClick={() => setPwOpen(true)}
                  title="Change Password"
                  className="p-2 rounded-lg border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
                >
                  <KeyRound size={15} />
                </button>
                <button
                  type="button"
                  onClick={() => {
                    onLogout();
                    navigate('/login');
                  }}
                  className="px-3 py-2 rounded-lg bg-red-50 hover:bg-red-100 dark:bg-red-500/15 dark:hover:bg-red-500/25 text-red-600 dark:text-red-400 font-semibold flex items-center gap-1"
                >
                  <LogOut size={14} />
                  <span className="hidden sm:inline">Logout</span>
                </button>
              </>
            ) : (
              <Link
                to="/login"
                className="px-3.5 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white font-semibold"
              >
                Login
              </Link>
            )}
          </div>
        </div>
      </header>

      {pwOpen && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center p-4 z-50">
          <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl p-6 max-w-sm w-full space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="font-bold text-slate-900 dark:text-white text-base">Change Password</h3>
              <button type="button" onClick={() => setPwOpen(false)} className="text-slate-400 hover:text-slate-700 dark:hover:text-white">
                <X size={18} />
              </button>
            </div>
            <AlertBox type={pwMsg.type} message={pwMsg.text} />
            <form onSubmit={handleChangePassword} className="space-y-3 text-xs">
              <input
                type="password"
                required
                placeholder="Current Password"
                value={pwForm.current_password}
                onChange={(e) => setPwForm({ ...pwForm, current_password: e.target.value })}
                className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
              />
              <input
                type="password"
                required
                minLength={6}
                placeholder="New Password (min 6 chars)"
                value={pwForm.new_password}
                onChange={(e) => setPwForm({ ...pwForm, new_password: e.target.value })}
                className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
              />
              <button type="submit" className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
                Update Password
              </button>
            </form>
          </div>
        </div>
      )}
    </>
  );
}
