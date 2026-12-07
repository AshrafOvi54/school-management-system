import { useEffect, useState } from 'react';
import { CalendarClock, Trash2 } from 'lucide-react';
import API from '../../api';
import { AlertBox } from '../CommonUI';

const DAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Saturday'];

// AdminRoutine: অ্যাডমিন প্রতিটি ক্লাস (১–১০) এর জন্য দিন, সময়, বিষয় ও শিক্ষকসহ রুটিন তৈরি ও ডিলিট করবে
export default function AdminRoutine() {
  const [classes, setClasses] = useState([]);
  const [subjects, setSubjects] = useState([]);
  const [teachers, setTeachers] = useState([]);
  const [routines, setRoutines] = useState([]);
  const [selectedClass, setSelectedClass] = useState('');
  const [form, setForm] = useState({
    class_id: '',
    subject_id: '',
    teacher_id: '',
    day_of_week: 'Sunday',
    start_time: '09:00 AM',
    end_time: '09:45 AM',
    room_no: '',
  });
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reloadRoutines = async (cid = selectedClass) => {
    const res = await API.get('/routines', { params: cid ? { class_id: cid } : undefined });
    setRoutines(res.data.routines || []);
  };

  useEffect(() => {
    let active = true;
    Promise.all([
      API.get('/classes'),
      API.get('/subjects'),
      API.get('/teachers'),
      API.get('/routines'),
    ]).then(([cRes, sRes, tRes, rRes]) => {
      if (!active) return;
      const cls = cRes.data.classes || [];
      const subs = sRes.data.subjects || [];
      setClasses(cls);
      setSubjects(subs);
      setTeachers(tRes.data.teachers || []);
      setRoutines(rRes.data.routines || []);

      const defaultCls = cls.find((c) => subs.some((s) => s.class_id === c.id)) || cls[0];
      if (defaultCls) {
        const cid = String(defaultCls.id);
        const firstSub = subs.find((s) => String(s.class_id) === cid);
        setForm((p) => ({
          ...p,
          class_id: cid,
          subject_id: firstSub ? String(firstSub.id) : '',
          room_no: defaultCls.room_no || '',
        }));
      }
    });
    return () => {
      active = false;
    };
  }, []);

  const classSubjects = subjects.filter((s) => String(s.class_id) === String(form.class_id));

  const handleAdd = async (e) => {
    e.preventDefault();
    setMsg({ type: 'success', text: '' });
    if (!form.subject_id) {
      setMsg({ type: 'error', text: 'Please add/select a subject for this class first.' });
      return;
    }
    try {
      await API.post('/admin/routines', {
        class_id: Number(form.class_id),
        subject_id: Number(form.subject_id),
        teacher_id: form.teacher_id ? Number(form.teacher_id) : null,
        day_of_week: form.day_of_week,
        start_time: form.start_time,
        end_time: form.end_time,
        room_no: form.room_no,
      });
      setMsg({ type: 'success', text: 'Routine slot added!' });
      reloadRoutines();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to add routine' });
    }
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div className="lg:col-span-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="font-bold text-base text-slate-900 dark:text-white flex items-center gap-2">
            <CalendarClock size={18} className="text-indigo-600 dark:text-indigo-400" />
            <span>Class Routines ({routines.length})</span>
          </h3>
          <select
            value={selectedClass}
            onChange={(e) => {
              setSelectedClass(e.target.value);
              reloadRoutines(e.target.value);
            }}
            className="bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg px-3 py-1.5 text-xs"
          >
            <option value="">All Classes (1–10)</option>
            {classes.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name} - {c.section}
              </option>
            ))}
          </select>
        </div>

        {routines.length === 0 ? (
          <p className="text-xs text-slate-500 py-6 text-center">No routine slots added for this filter yet.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="bg-slate-100 dark:bg-slate-950 text-slate-600 dark:text-slate-400 uppercase">
                <tr>
                  <th className="py-2.5 px-3">Day</th>
                  <th className="py-2.5 px-3">Time</th>
                  <th className="py-2.5 px-3">Class</th>
                  <th className="py-2.5 px-3">Subject</th>
                  <th className="py-2.5 px-3">Teacher</th>
                  <th className="py-2.5 px-3">Room</th>
                  <th className="py-2.5 px-3 text-right">Action</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-200 dark:divide-slate-800">
                {routines.map((r) => (
                  <tr key={r.id}>
                    <td className="py-2.5 px-3 font-semibold text-indigo-600 dark:text-indigo-400">{r.day_of_week}</td>
                    <td className="py-2.5 px-3 font-mono whitespace-nowrap">
                      {r.start_time} – {r.end_time}
                    </td>
                    <td className="py-2.5 px-3">
                      {r.class?.name} ({r.class?.section})
                    </td>
                    <td className="py-2.5 px-3 font-semibold text-slate-900 dark:text-white">{r.subject?.name}</td>
                    <td className="py-2.5 px-3 text-slate-500">{r.teacher?.name || 'TBA'}</td>
                    <td className="py-2.5 px-3 font-mono text-slate-500">{r.room_no || 'TBA'}</td>
                    <td className="py-2.5 px-3 text-right">
                      <button
                        type="button"
                        onClick={async () => {
                          await API.delete(`/admin/routines/${r.id}`);
                          reloadRoutines();
                        }}
                        className="p-1.5 text-red-500 hover:bg-red-50 dark:hover:bg-red-500/15 rounded"
                      >
                        <Trash2 size={13} />
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <form onSubmit={handleAdd} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 h-fit space-y-3 text-xs">
        <h3 className="font-bold text-base text-slate-900 dark:text-white">Add Class Routine Slot</h3>
        <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className="block text-slate-500 mb-1">Class</label>
            <select
              value={form.class_id}
              onChange={(e) => {
                const cid = e.target.value;
                const clsObj = classes.find((c) => String(c.id) === cid);
                const firstSub = subjects.find((s) => String(s.class_id) === cid);
                setForm({
                  ...form,
                  class_id: cid,
                  subject_id: firstSub ? String(firstSub.id) : '',
                  room_no: clsObj?.room_no || '',
                });
              }}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            >
              {classes.map((c) => (
                <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
              ))}
            </select>
          </div>

          <div>
            <label className="block text-slate-500 mb-1">Day</label>
            <select
              value={form.day_of_week}
              onChange={(e) => setForm({ ...form, day_of_week: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            >
              {DAYS.map((d) => (
                <option key={d} value={d}>{d}</option>
              ))}
            </select>
          </div>
        </div>

        <div>
          <label className="block text-slate-500 mb-1">Subject</label>
          <select
            value={form.subject_id}
            onChange={(e) => setForm({ ...form, subject_id: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          >
            {classSubjects.length === 0 ? (
              <option value="">No subjects in this class</option>
            ) : (
              classSubjects.map((s) => (
                <option key={s.id} value={s.id}>{s.name} ({s.code})</option>
              ))
            )}
          </select>
        </div>

        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className="block text-slate-500 mb-1">Start Time</label>
            <input
              type="text"
              required
              value={form.start_time}
              onChange={(e) => setForm({ ...form, start_time: e.target.value })}
              placeholder="09:00 AM"
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
          <div>
            <label className="block text-slate-500 mb-1">End Time</label>
            <input
              type="text"
              required
              value={form.end_time}
              onChange={(e) => setForm({ ...form, end_time: e.target.value })}
              placeholder="09:45 AM"
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
        </div>

        <div className="grid grid-cols-2 gap-2">
          <div>
            <label className="block text-slate-500 mb-1">Teacher (Optional)</label>
            <select
              value={form.teacher_id}
              onChange={(e) => setForm({ ...form, teacher_id: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            >
              <option value="">Any Teacher</option>
              {teachers.map((t) => (
                <option key={t.id} value={t.id}>{t.name}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="block text-slate-500 mb-1">Room No</label>
            <input
              type="text"
              value={form.room_no}
              onChange={(e) => setForm({ ...form, room_no: e.target.value })}
              placeholder="Room 101"
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
        </div>

        <button type="submit" className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
          Add Routine Slot
        </button>
      </form>
    </div>
  );
}
