import React, { useState } from 'react';
import API from './api';
import { ShieldCheck, AlertCircle, ArrowLeft, Search, School, CheckCircle, Award } from 'lucide-react';

export default function PublicVerify({ onBack }) {
  const [hash, setHash] = useState('');
  const [result, setResult] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleVerify = async (e) => {
    e.preventDefault();
    if (!hash.trim()) return;

    setError('');
    setResult(null);
    setLoading(true);

    try {
      const res = await API.get(`/public/verify-result/${hash.trim()}`);
      setResult(res.data);
    } catch (err) {
      setError(err.response?.data?.message || 'Invalid or forged result hash. Record not found.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col items-center justify-center p-4">
      <div className="w-full max-w-2xl bg-slate-900 border border-slate-800 rounded-3xl shadow-2xl p-6 sm:p-8">
        
        <div className="flex items-center justify-between mb-6 pb-4 border-b border-slate-800">
          <button
            onClick={onBack}
            className="flex items-center gap-1.5 text-xs text-slate-400 hover:text-white transition"
          >
            <ArrowLeft size={16} />
            <span>Back to Login</span>
          </button>
          <div className="flex items-center gap-2 text-indigo-400 text-xs font-semibold">
            <ShieldCheck size={16} />
            <span>Official Academic Verifier</span>
          </div>
        </div>

        <div className="text-center mb-8">
          <div className="inline-flex p-3 bg-indigo-600/20 text-indigo-400 rounded-2xl mb-3">
            <School size={36} />
          </div>
          <h1 className="text-2xl font-bold text-white tracking-wide">
            Transcript & Certificate Verification
          </h1>
          <p className="text-slate-400 text-xs mt-1">
            Verify official academic credentials against the immutable database registry.
          </p>
        </div>

        <form onSubmit={handleVerify} className="mb-6 space-y-3">
          <div className="relative">
            <Search className="absolute left-3.5 top-3.5 text-slate-500" size={18} />
            <input
              type="text"
              required
              placeholder="Paste 64-character SHA-256 Verification Hash..."
              value={hash}
              onChange={(e) => setHash(e.target.value)}
              className="w-full bg-slate-950 border border-slate-800 text-white rounded-xl pl-10 pr-4 py-3 text-xs font-mono focus:outline-none focus:border-indigo-500"
            />
          </div>

          <div className="flex items-center justify-between text-xs px-1">
            <span className="text-slate-500">Need a sample hash to test?</span>
            <button
              type="button"
              onClick={() => setHash('c2c0d5e5b1d2fccafdb22480b544c1ca54cf3a845d07b7f05ed0bf51792640d0')}
              className="text-indigo-400 hover:text-indigo-300 font-medium underline underline-offset-2"
            >
              Paste Karim's Hash (GPA 4.50)
            </button>
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full py-3 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold rounded-xl text-xs transition disabled:opacity-50 flex items-center justify-center gap-2"
          >
            {loading ? 'Verifying with Academic Board...' : 'Verify Authenticity'}
          </button>
        </form>

        {error && (
          <div className="p-4 bg-red-500/10 border border-red-500/20 rounded-2xl flex items-start gap-3 text-red-400 text-xs">
            <AlertCircle size={20} className="shrink-0 mt-0.5" />
            <div>
              <p className="font-bold uppercase tracking-wider">Verification Failed (Tampered / Invalid)</p>
              <p className="mt-0.5 text-slate-300">{error}</p>
            </div>
          </div>
        )}

        {result && (
          <div className="p-6 bg-slate-950 border-2 border-emerald-500/30 rounded-2xl space-y-4">
            <div className="flex items-center justify-between pb-3 border-b border-slate-800">
              <div className="flex items-center gap-2 text-emerald-400 font-bold text-sm">
                <CheckCircle size={20} />
                <span>OFFICIAL & AUTHENTIC TRANSCRIPT</span>
              </div>
              <span className="text-[10px] px-2 py-0.5 bg-emerald-500/20 text-emerald-300 rounded font-mono">
                VERIFIED
              </span>
            </div>

            <div className="grid grid-cols-2 gap-4 text-xs">
              <div>
                <p className="text-slate-500 uppercase text-[10px] font-bold">Student Name</p>
                <p className="font-bold text-white text-sm mt-0.5">{result.student_name}</p>
              </div>
              <div>
                <p className="text-slate-500 uppercase text-[10px] font-bold">Roll Number</p>
                <p className="font-mono font-bold text-indigo-400 text-sm mt-0.5">{result.roll_number}</p>
              </div>
              <div>
                <p className="text-slate-500 uppercase text-[10px] font-bold">Academic Class</p>
                <p className="text-slate-300 mt-0.5">{result.class}</p>
              </div>
              <div>
                <p className="text-slate-500 uppercase text-[10px] font-bold">Exam Session</p>
                <p className="text-slate-300 mt-0.5">{result.exam_name}</p>
              </div>
            </div>

            <div className="p-4 bg-slate-900 border border-slate-800 rounded-xl flex items-center justify-between">
              <div>
                <p className="text-slate-400 text-xs">Official Cumulative GPA</p>
                <p className="text-2xl font-extrabold text-amber-400 mt-0.5">{result.official_gpa}</p>
              </div>
              <div className="text-right">
                <p className="text-[10px] text-slate-500 font-mono">Certified Timestamp</p>
                <p className="text-xs text-slate-300 mt-0.5">{result.certified_at}</p>
              </div>
            </div>

            <p className="text-[10px] text-center text-slate-500">
              Issued and digitally signed by: <span className="text-slate-400 font-semibold">{result.issuer}</span>
            </p>
          </div>
        )}
      </div>
    </div>
  );
}
