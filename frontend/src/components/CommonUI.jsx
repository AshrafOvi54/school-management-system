import { useState } from 'react';
import { AlertCircle, CheckCircle2, X } from 'lucide-react';
import { resolveImageUrl } from '../api';

export function Avatar({ src, name = 'User', size = 'md' }) {
  const [imgError, setImgError] = useState(false);
  const resolved = resolveImageUrl(src);

  const initials =
    name
      .trim()
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((p) => p[0].toUpperCase())
      .join('') || '?';

  const sizeClass =
    size === 'sm' ? 'w-9 h-9 text-xs' : size === 'lg' ? 'w-14 h-14 text-base' : 'w-11 h-11 text-sm';

  if (resolved && !imgError) {
    return (
      <img
        src={resolved}
        alt={name}
        onError={() => setImgError(true)}
        className={`${sizeClass} rounded-full object-cover border border-slate-300 dark:border-slate-700 shrink-0`}
      />
    );
  }

  return (
    <div
      className={`${sizeClass} rounded-full bg-indigo-100 text-indigo-700 dark:bg-indigo-900/50 dark:text-indigo-300 border border-indigo-200 dark:border-indigo-700 flex items-center justify-center font-bold shrink-0`}
    >
      {initials}
    </div>
  );
}

export function CampusImage({ src, schoolName = 'Sunrise Model High School' }) {
  const [failedSrc, setFailedSrc] = useState('');
  const targetSrc = resolveImageUrl(src) || '/campus.jpg';

  if (failedSrc !== targetSrc) {
    return (
      <img
        src={targetSrc}
        alt={schoolName}
        onError={() => setFailedSrc(targetSrc)}
        className="w-full h-full object-cover"
      />
    );
  }

  return (
    <div className="w-full h-full bg-indigo-50 dark:bg-slate-900 flex flex-col items-center justify-center p-6 text-center">
      <svg viewBox="0 0 400 220" className="w-full max-w-sm h-40">
        <rect x="65" y="75" width="270" height="110" rx="6" fill="#e0e7ff" stroke="#4f46e5" strokeWidth="2" />
        <polygon points="50,75 200,25 350,75" fill="#c7d2fe" stroke="#4f46e5" strokeWidth="2" />
        <rect x="172" y="120" width="56" height="65" rx="4" fill="#4f46e5" />
        <rect x="30" y="185" width="340" height="10" rx="5" fill="#10b981" fillOpacity="0.5" />
      </svg>
      <p className="text-xs font-semibold text-slate-600 dark:text-slate-300 mt-2">{schoolName}</p>
    </div>
  );
}

export function AlertBox({ type = 'success', message, onClose }) {
  if (!message) return null;
  const isErr = type === 'error';
  return (
    <div
      className={`p-3 rounded-lg border text-xs font-medium flex items-center justify-between gap-2 ${
        isErr
          ? 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/10 dark:text-red-400 dark:border-red-500/30'
          : 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/10 dark:text-emerald-400 dark:border-emerald-500/30'
      }`}
    >
      <div className="flex items-center gap-2">
        {isErr ? <AlertCircle size={15} /> : <CheckCircle2 size={15} />}
        <span>{message}</span>
      </div>
      {onClose && (
        <button type="button" onClick={onClose} className="opacity-70 hover:opacity-100">
          <X size={14} />
        </button>
      )}
    </div>
  );
}

export function Badge({ status }) {
  const s = String(status || '').toLowerCase();
  const styles = {
    present: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
    approved: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
    resolved: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
    completed: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400',
    late: 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400',
    pending: 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-400',
    in_progress: 'bg-sky-100 text-sky-700 dark:bg-sky-500/15 dark:text-sky-400',
    open: 'bg-indigo-100 text-indigo-700 dark:bg-indigo-500/15 dark:text-indigo-400',
    absent: 'bg-red-100 text-red-700 dark:bg-red-500/15 dark:text-red-400',
    rejected: 'bg-red-100 text-red-700 dark:bg-red-500/15 dark:text-red-400',
  };
  return (
    <span
      className={`px-2.5 py-0.5 rounded-full text-[11px] font-semibold uppercase ${
        styles[s] || 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-300'
      }`}
    >
      {String(status || 'N/A').replace('_', ' ')}
    </span>
  );
}
