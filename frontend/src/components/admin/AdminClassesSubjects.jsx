import { useEffect, useState } from 'react';
import { Trash2 } from 'lucide-react';
import API from '../../api';
import { AlertBox } from '../CommonUI';

// AdminClassesSubjects: ক্লাস ১–১০, বিষয় এবং পরীক্ষা তৈরি/ডিলিট করার সহজ কম্পোনেন্ট
export default function AdminClassesSubjects({ onChanged }) {
  const [classes, setClasses] = useState([]);
  const [subjects, setSubjects] = useState([]);
  const [exams, setExams] = useState([]);
  const [teachers, setTeachers] = useState([]);

  const [classForm, setClassForm] = useState({ name: '', section: 'A', room_no: '' });
  const [subForm, setSubForm] = useState({ class_id: '', teacher_id: '', name: '', code: '' });
  const [examForm, setExamForm] = useState({ name: '', term: 'Final' });
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reload = async () => {
    const [cRes, sRes, eRes, tRes] = await Promise.all([
      API.get('/classes'),
      API.get('/subjects'),
      API.get('/exams'),
      API.get('/teachers'),
    ]);
    setClasses(cRes.data.classes || []);
    setSubjects(sRes.data.subjects || []);
    setExams(eRes.data.exams || []);
    setTeachers(tRes.data.teachers || []);
  };

  useEffect(() => {
    let active = true;
    Promise.all([API.get('/classes'), API.get('/subjects'), API.get('/exams'), API.get('/teachers')]).then(
      ([cRes, sRes, eRes, tRes]) => {
        if (!active) return;
        const cls = cRes.data.classes || [];
        setClasses(cls);
        setSubjects(sRes.data.subjects || []);
        setExams(eRes.data.exams || []);
        setTeachers(tRes.data.teachers || []);
        if (cls.length > 0) setSubForm((p) => ({ ...p, class_id: String(cls[0].id) }));
      }
    );
    return () => {
      active = false;
    };
  }, []);

  const addClass = async (e) => {
    e.preventDefault();
    try {
      await API.post('/admin/classes', classForm);
      setMsg({ type: 'success', text: 'Class added!' });
      setClassForm({ name: '', section: 'A', room_no: '' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to add class' });
    }
  };

  const addSubject = async (e) => {
    e.preventDefault();
    try {
      await API.post('/admin/subjects', {
        class_id: Number(subForm.class_id),
        teacher_id: subForm.teacher_id ? Number(subForm.teacher_id) : null,
        name: subForm.name,
        code: subForm.code,
      });
      setMsg({ type: 'success', text: 'Subject added!' });
      setSubForm((p) => ({ ...p, name: '', code: '' }));
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to add subject' });
    }
  };

  const addExam = async (e) => {
    e.preventDefault();
    try {
      await API.post('/admin/exams', examForm);
      setMsg({ type: 'success', text: 'Exam created!' });
      setExamForm({ name: '', term: 'Final' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to create exam' });
    }
  };

  return (
    <div className="space-y-6">
      <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 text-xs">
        <form onSubmit={addClass} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-2.5">
          <h4 className="font-bold text-sm text-slate-900 dark:text-white">Add Class / Section</h4>
          <input
            type="text"
            required
            placeholder="Class Name (e.g. Class 10)"
            value={classForm.name}
            onChange={(e) => setClassForm({ ...classForm, name: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          />
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              required
              placeholder="Section (B)"
              value={classForm.section}
              onChange={(e) => setClassForm({ ...classForm, section: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
            <input
              type="text"
              placeholder="Room No"
              value={classForm.room_no}
              onChange={(e) => setClassForm({ ...classForm, room_no: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
          <button type="submit" className="w-full py-2 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold rounded-lg">
            Save Class
          </button>
        </form>

        <form onSubmit={addSubject} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-2.5">
          <h4 className="font-bold text-sm text-slate-900 dark:text-white">Add Subject</h4>
          <div className="grid grid-cols-2 gap-2">
            <select
              value={subForm.class_id}
              onChange={(e) => setSubForm({ ...subForm, class_id: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            >
              {classes.map((c) => (
                <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
              ))}
            </select>
            <input
              type="text"
              required
              placeholder="Code (MATH101)"
              value={subForm.code}
              onChange={(e) => setSubForm({ ...subForm, code: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2 uppercase"
            />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              required
              placeholder="Subject Name"
              value={subForm.name}
              onChange={(e) => setSubForm({ ...subForm, name: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
            <select
              value={subForm.teacher_id}
              onChange={(e) => setSubForm({ ...subForm, teacher_id: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            >
              <option value="">Any Teacher</option>
              {teachers.map((t) => (
                <option key={t.id} value={t.id}>{t.name}</option>
              ))}
            </select>
          </div>
          <button type="submit" className="w-full py-2 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
            Save Subject
          </button>
        </form>

        <form onSubmit={addExam} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-2.5">
          <h4 className="font-bold text-sm text-slate-900 dark:text-white">Create Exam</h4>
          <input
            type="text"
            required
            placeholder="Exam Name (e.g. Midterm 2026)"
            value={examForm.name}
            onChange={(e) => setExamForm({ ...examForm, name: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          />
          <input
            type="text"
            placeholder="Term (Midterm / Final)"
            value={examForm.term}
            onChange={(e) => setExamForm({ ...examForm, term: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          />
          <button type="submit" className="w-full py-2 bg-amber-600 hover:bg-amber-700 text-white font-semibold rounded-lg">
            Create Exam
          </button>
        </form>
      </div>

      {/* ক্লাস ১–১০ তালিকা */}
      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-3">
        <h3 className="font-bold text-sm text-slate-900 dark:text-white">Classes 1–10</h3>
        <div className="grid grid-cols-2 sm:grid-cols-5 gap-3 text-xs">
          {classes.map((c) => (
            <div key={c.id} className="p-3 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg flex justify-between items-start">
              <div>
                <p className="font-bold text-slate-900 dark:text-white">{c.name} ({c.section})</p>
                <p className="text-slate-500">{c.room_no || 'TBA'}</p>
                <p className="text-emerald-600 dark:text-emerald-400 font-semibold mt-1">{c.student_count ?? 0} students</p>
              </div>
              <button
                type="button"
                onClick={async () => {
                  try {
                    await API.delete(`/admin/classes/${c.id}`);
                    reload();
                  } catch (err) {
                    setMsg({ type: 'error', text: err.response?.data?.error || 'Cannot delete class' });
                  }
                }}
                className="text-red-500 hover:text-red-700"
                title="Delete empty class"
              >
                <Trash2 size={13} />
              </button>
            </div>
          ))}
        </div>
      </div>

      {/* বিষয় ও পরীক্ষা তালিকা */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
        <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-2">
          <h3 className="font-bold text-sm text-slate-900 dark:text-white">Subjects ({subjects.length})</h3>
          {subjects.map((s) => (
            <div key={s.id} className="p-2.5 bg-slate-50 dark:bg-slate-950 rounded-lg flex items-center justify-between">
              <span>
                <strong className="text-indigo-600 dark:text-indigo-400 font-mono">{s.code}</strong> {s.name} ({s.class?.name})
              </span>
              <button
                type="button"
                onClick={async () => {
                  await API.delete(`/admin/subjects/${s.id}`);
                  reload();
                }}
                className="text-red-500"
              >
                <Trash2 size={13} />
              </button>
            </div>
          ))}
        </div>

        <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-2">
          <h3 className="font-bold text-sm text-slate-900 dark:text-white">Exams ({exams.length})</h3>
          {exams.map((ex) => (
            <div key={ex.id} className="p-2.5 bg-slate-50 dark:bg-slate-950 rounded-lg flex items-center justify-between">
              <span>
                <strong className="text-slate-900 dark:text-white">{ex.name}</strong> ({ex.term || 'General'})
              </span>
              <button
                type="button"
                onClick={async () => {
                  await API.delete(`/admin/exams/${ex.id}`);
                  reload();
                }}
                className="text-red-500"
              >
                <Trash2 size={13} />
              </button>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
