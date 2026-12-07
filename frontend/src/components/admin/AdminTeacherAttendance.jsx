import { useEffect, useState } from 'react';
import { UserCheck } from 'lucide-react';
import API from '../../api';
import { AlertBox, Avatar } from '../CommonUI';

// AdminTeacherAttendance: অ্যাডমিন এখান থেকে প্রতিদিন শিক্ষকদের হাজিরা (Present / Late / Absent) নেবেন
export default function AdminTeacherAttendance() {
  const [teachers, setTeachers] = useState([]);
  const [date, setDate] = useState(() => new Date().toISOString().split('T')[0]);
  const [records, setRecords] = useState({});
  const [msg, setMsg] = useState({ type: 'success', text: '' });
  const [saving, setSaving] = useState(false);

  const loadForDate = async (teacherList, targetDate) => {
    const map = {};
    teacherList.forEach((t) => {
      map[t.id] = 'present';
    });
    try {
      const res = await API.get('/admin/teacher-attendance', { params: { date: targetDate } });
      (res.data.attendances || []).forEach((a) => {
        map[a.teacher_id] = a.status;
      });
    } catch {
      // আগে সেভ না থাকলে ডিফল্ট present থাকবে
    }
    setRecords(map);
  };

  useEffect(() => {
    let active = true;
    async function init() {
      const today = new Date().toISOString().split('T')[0];
      const [tRes, aRes] = await Promise.all([
        API.get('/teachers'),
        API.get('/admin/teacher-attendance', { params: { date: today } }).catch(() => ({
          data: { attendances: [] },
        })),
      ]);
      if (!active) return;
      const list = tRes.data.teachers || [];
      setTeachers(list);
      const map = {};
      list.forEach((t) => {
        map[t.id] = 'present';
      });
      (aRes.data.attendances || []).forEach((a) => {
        map[a.teacher_id] = a.status;
      });
      setRecords(map);
    }
    init();
    return () => {
      active = false;
    };
  }, []);

  const handleSave = async () => {
    if (teachers.length === 0) return;
    setSaving(true);
    setMsg({ type: 'success', text: '' });
    try {
      const payload = teachers.map((t) => ({
        teacher_id: t.id,
        status: records[t.id] || 'present',
      }));
      const res = await API.post('/admin/teacher-attendance/mark', {
        date,
        records: payload,
      });
      setMsg({
        type: 'success',
        text: `Teacher attendance saved! Total: ${res.data.total_recorded}, Absent: ${res.data.absent_count}.`,
      });
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to save teacher attendance' });
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h3 className="font-bold text-base text-slate-900 dark:text-white flex items-center gap-2">
            <UserCheck size={18} className="text-indigo-600 dark:text-indigo-400" />
            <span>Teacher Daily Attendance</span>
          </h3>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            Admin records daily faculty attendance (Present / Late / Absent).
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-xs">
          <input
            type="date"
            value={date}
            onChange={(e) => {
              setDate(e.target.value);
              loadForDate(teachers, e.target.value);
            }}
            className="bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg px-3 py-2"
          />
          <button
            type="button"
            onClick={() => {
              const all = {};
              teachers.forEach((t) => {
                all[t.id] = 'present';
              });
              setRecords(all);
            }}
            className="px-3 py-2 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 rounded-lg font-medium"
          >
            Mark All Present
          </button>
        </div>
      </div>

      <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

      {teachers.length === 0 ? (
        <p className="text-xs text-slate-500 py-6 text-center">No teachers appointed yet.</p>
      ) : (
        <>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-slate-100 dark:bg-slate-950 text-slate-600 dark:text-slate-400 uppercase">
                <tr>
                  <th className="py-2.5 px-3">Teacher</th>
                  <th className="py-2.5 px-3">Designation</th>
                  <th className="py-2.5 px-3">Specialty</th>
                  <th className="py-2.5 px-3 text-right">Status</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 dark:divide-slate-800">
                {teachers.map((t) => {
                  const st = records[t.id] || 'present';
                  return (
                    <tr key={t.id}>
                      <td className="py-2.5 px-3">
                        <div className="flex items-center gap-2.5">
                          <Avatar src={t.avatar_url} name={t.name} size="sm" />
                          <div>
                            <p className="font-semibold text-slate-900 dark:text-white">{t.name}</p>
                            <p className="text-[11px] text-slate-500">{t.email}</p>
                          </div>
                        </div>
                      </td>
                      <td className="py-2.5 px-3 text-slate-600 dark:text-slate-300">{t.designation}</td>
                      <td className="py-2.5 px-3 text-slate-500">{t.subject_specialty || '—'}</td>
                      <td className="py-2.5 px-3 text-right">
                        <div className="inline-flex gap-1 bg-slate-100 dark:bg-slate-950 p-1 rounded-lg border border-slate-200 dark:border-slate-800">
                          {[
                            { id: 'present', label: 'Present', cls: 'bg-emerald-600 text-white' },
                            { id: 'late', label: 'Late', cls: 'bg-amber-500 text-white' },
                            { id: 'absent', label: 'Absent', cls: 'bg-red-600 text-white' },
                          ].map((opt) => (
                            <button
                              key={opt.id}
                              type="button"
                              onClick={() => setRecords((prev) => ({ ...prev, [t.id]: opt.id }))}
                              className={`px-2.5 py-1 rounded text-[11px] font-semibold ${
                                st === opt.id ? opt.cls : 'text-slate-600 dark:text-slate-400'
                              }`}
                            >
                              {opt.label}
                            </button>
                          ))}
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          <div className="flex justify-end">
            <button
              type="button"
              disabled={saving}
              onClick={handleSave}
              className="px-5 py-2 bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-semibold rounded-lg disabled:opacity-50"
            >
              {saving ? 'Saving...' : 'Save Teacher Attendance'}
            </button>
          </div>
        </>
      )}
    </div>
  );
}
