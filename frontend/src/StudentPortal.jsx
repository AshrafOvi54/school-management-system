import React, { useState, useEffect } from 'react';
import API from './api';
import { 
  User, Calendar, Award, Bell, LogOut, School, 
  Clock, ShieldCheck, Printer, ExternalLink 
} from 'lucide-react';

export default function StudentPortal({ user, onLogout, onOpenVerify }) {
  const [attendance, setAttendance] = useState(null);
  const [reportCard, setReportCard] = useState(null);
  const [notices, setNotices] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchStudentData = async () => {
      setLoading(true);
      try {
        const attRes = await API.get('/attendance/my-report');
        setAttendance(attRes.data);

        if (attRes.data?.student_id) {
          try {
            const repRes = await API.get(`/reports/student/${attRes.data.student_id}/exam/1`);
            setReportCard(repRes.data);
          } catch (e) {
            console.log("No report card published yet");
          }
        }

        const notRes = await API.get('/notices');
        setNotices(notRes.data.notices || []);
      } catch (err) {
        console.error("Failed to load student data", err);
      } finally {
        setLoading(false);
      }
    };

    fetchStudentData();
  }, []);

  const handlePrint = () => {
    window.print();
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col">
      <header className="print:hidden bg-slate-900 border-b border-slate-800 px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="p-2 bg-indigo-600/20 text-indigo-400 rounded-xl">
            <School size={28} />
          </div>
          <div>
            <h1 className="text-xl font-bold text-white tracking-wide">Student Academic Portal</h1>
            <p className="text-xs text-slate-400">Welcome, {user.name} 👋</p>
          </div>
        </div>

        <div className="flex items-center gap-3">
          {onOpenVerify && (
            <button
              onClick={onOpenVerify}
              className="flex items-center gap-1.5 px-3 py-2 bg-indigo-600/20 hover:bg-indigo-600/30 text-indigo-400 rounded-xl text-xs font-semibold transition"
            >
              <ShieldCheck size={16} />
              <span>Verify Portal</span>
            </button>
          )}

          <button
            onClick={onLogout}
            className="flex items-center gap-2 px-4 py-2 bg-red-600/20 hover:bg-red-600/30 text-red-400 rounded-xl text-sm font-semibold transition"
          >
            <LogOut size={16} />
            <span>Logout</span>
          </button>
        </div>
      </header>

      <main className="flex-1 p-6 max-w-6xl w-full mx-auto space-y-6">
        <div className="print:hidden grid grid-cols-1 md:grid-cols-3 gap-5">
          <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl flex items-center gap-4">
            <div className="w-16 h-16 rounded-2xl bg-indigo-600/20 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
              <User size={32} />
            </div>
            <div>
              <span className="text-[10px] px-2 py-0.5 bg-indigo-500/20 text-indigo-400 rounded-full font-mono uppercase font-bold">
                Student Profile
              </span>
              <h2 className="text-lg font-bold text-white mt-1">{user.name}</h2>
              <p className="text-xs text-slate-400">{user.email}</p>
            </div>
          </div>

          <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
            <div className="flex items-center justify-between">
              <p className="text-slate-400 text-xs uppercase font-bold">Attendance Rate</p>
              <Calendar className="text-emerald-400" size={22} />
            </div>
            <h3 className="text-3xl font-extrabold text-white mt-2">
              {attendance ? Number(attendance.percentage).toFixed(0) : 0}%
            </h3>
            <p className="text-xs text-slate-500 mt-1">
              Present: {attendance?.present_days || 0} of {attendance?.total_days || 0} total days
            </p>
          </div>

          <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
            <div className="flex items-center justify-between">
              <p className="text-slate-400 text-xs uppercase font-bold">Academic GPA</p>
              <Award className="text-amber-400" size={22} />
            </div>
            <h3 className="text-3xl font-extrabold text-amber-400 mt-2">
              {reportCard?.gpa || 'Pending'}
            </h3>
            <p className="text-xs text-slate-500 mt-1">
              Status: <span className="font-bold text-emerald-400">{reportCard?.status || 'Active'}</span>
            </p>
          </div>
        </div>

        <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6 print:bg-white print:text-black print:border-none">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-4">
            <h3 className="text-lg font-bold text-white print:text-black flex items-center gap-2">
              <Award size={20} className="text-amber-400 print:text-indigo-600" />
              <span>Official Academic Transcript & Marks</span>
            </h3>

            <div className="print:hidden flex items-center gap-2">
              <button
                type="button"
                onClick={handlePrint}
                className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-xs font-semibold flex items-center gap-1.5 transition shadow-lg shadow-indigo-600/30"
              >
                <Printer size={16} />
                <span>Print Marksheet</span>
              </button>
              {reportCard && (
                <span className="px-3 py-1 bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 rounded-full text-xs font-semibold flex items-center gap-1.5">
                  <ShieldCheck size={16} />
                  <span>Digitally Verified</span>
                </span>
              )}
            </div>
          </div>

          {!reportCard ? (
            <div className="p-8 text-center text-slate-500 bg-slate-950/50 rounded-xl border border-slate-800/80">
              <Clock size={36} className="mx-auto mb-2 opacity-50" />
              <p>Exam results have not been published by your teachers yet.</p>
            </div>
          ) : (
            <div className="space-y-4">
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm print:border print:border-slate-300">
                  <thead className="bg-slate-950 text-slate-400 uppercase text-xs print:bg-slate-100 print:text-black">
                    <tr>
                      <th className="py-3 px-4 rounded-l-lg">Subject Code</th>
                      <th className="py-3 px-4">Subject Name</th>
                      <th className="py-3 px-4">Marks (100)</th>
                      <th className="py-3 px-4">Grade</th>
                      <th className="py-3 px-4 rounded-r-lg">Grade Point</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-800 text-slate-300 print:divide-slate-300 print:text-black">
                    {reportCard.results?.map((m) => (
                      <tr key={m.id} className="hover:bg-slate-800/40 transition">
                        <td className="py-3 px-4 font-mono font-bold text-indigo-400 print:text-black">{m.subject?.code}</td>
                        <td className="py-3 px-4 font-semibold text-white print:text-black">{m.subject?.name}</td>
                        <td className="py-3 px-4 font-mono">{m.marks_obtained}</td>
                        <td className="py-3 px-4"><span className="px-2.5 py-0.5 bg-indigo-600/20 text-indigo-400 print:text-black rounded font-bold">{m.grade}</span></td>
                        <td className="py-3 px-4 font-bold text-white print:text-black">{m.grade_point.toFixed(2)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="p-4 bg-slate-950/80 rounded-xl border border-slate-800 print:border-slate-300 print:bg-slate-50 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs">
                <div>
                  <p className="text-slate-400 print:text-slate-600 font-bold uppercase tracking-wider text-[10px]">Cryptographic Tamper-Proof Seal</p>
                  <p className="font-mono text-indigo-400 print:text-black text-xs mt-0.5 break-all">
                    {reportCard.verification_hash}
                  </p>
                </div>
                <button
                  type="button"
                  onClick={onOpenVerify}
                  className="print:hidden px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-lg font-semibold shrink-0 transition flex items-center gap-1.5"
                >
                  <ExternalLink size={14} />
                  <span>Verify Online</span>
                </button>
              </div>
            </div>
          )}
        </div>

        <div className="print:hidden bg-slate-900 border border-slate-800 rounded-2xl p-6">
          <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
            <Bell size={20} className="text-indigo-400" />
            <span>School Notices</span>
          </h3>
          <div className="space-y-3">
            {notices.map((n) => (
              <div key={n.id} className="p-4 bg-slate-950/60 rounded-xl border border-slate-800/80">
                <h4 className="font-bold text-white">{n.title}</h4>
                <p className="text-slate-300 text-sm mt-1">{n.content}</p>
                <p className="text-xs text-slate-500 mt-2">{new Date(n.created_at).toLocaleDateString()}</p>
              </div>
            ))}
          </div>
        </div>
      </main>
    </div>
  );
}
