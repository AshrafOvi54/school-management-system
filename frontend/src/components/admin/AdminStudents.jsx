import { useEffect, useState } from 'react';
import { PlusCircle, Search, Pencil, Trash2 } from 'lucide-react';
import API from '../../api';
import { AlertBox, Avatar } from '../CommonUI';
import ImageUploadField from '../ImageUploadField';

const EMPTY = {
  name: '',
  email: '',
  password: 'studentpass123',
  class_id: '',
  roll_number: '',
  guardian_phone: '',
  blood_group: 'A+',
  avatar_url: '',
};

// AdminStudents: স্টুডেন্ট সার্চ, ভর্তি, এডিট ও ডিলিট করার সহজ কম্পোনেন্ট
export default function AdminStudents({ onChanged }) {
  const [students, setStudents] = useState([]);
  const [classes, setClasses] = useState([]);
  const [search, setSearch] = useState('');
  const [classFilter, setClassFilter] = useState('');
  const [form, setForm] = useState(EMPTY);
  const [editingId, setEditingId] = useState(null);
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reload = async (q = search, cid = classFilter) => {
    const params = {};
    if (q.trim()) params.search = q.trim();
    if (cid) params.class_id = cid;
    const [stRes, clRes] = await Promise.all([API.get('/students', { params }), API.get('/classes')]);
    setStudents(stRes.data.students || []);
    setClasses(clRes.data.classes || []);
  };

  useEffect(() => {
    let active = true;
    Promise.all([API.get('/students'), API.get('/classes')]).then(([stRes, clRes]) => {
      if (!active) return;
      const cls = clRes.data.classes || [];
      setStudents(stRes.data.students || []);
      setClasses(cls);
      if (cls.length > 0) setForm((p) => ({ ...p, class_id: String(cls[0].id) }));
    });
    return () => {
      active = false;
    };
  }, []);

  const handleSave = async (e) => {
    e.preventDefault();
    setMsg({ type: 'success', text: '' });
    try {
      const payload = { ...form, class_id: Number(form.class_id) };
      if (editingId) {
        delete payload.password;
        await API.put(`/admin/students/${editingId}`, payload);
        setMsg({ type: 'success', text: 'Student updated!' });
      } else {
        await API.post('/admin/students', payload);
        setMsg({ type: 'success', text: 'Student enrolled!' });
      }
      setEditingId(null);
      setForm({ ...EMPTY, class_id: classes[0]?.id ? String(classes[0].id) : '' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to save student' });
    }
  };

  const handleDelete = async (s) => {
    if (!window.confirm(`Remove student "${s.user?.name}"?`)) return;
    try {
      await API.delete(`/admin/students/${s.id}`);
      setMsg({ type: 'success', text: 'Student deleted!' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to delete student' });
    }
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div className="lg:col-span-2 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-4">
        <div className="flex flex-wrap gap-2 items-center justify-between">
          <h3 className="font-bold text-base text-slate-900 dark:text-white">Students ({students.length})</h3>
          <div className="flex flex-wrap gap-2 text-xs">
            <div className="relative">
              <Search size={14} className="absolute left-2.5 top-2.5 text-slate-400" />
              <input
                type="text"
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  reload(e.target.value, classFilter);
                }}
                placeholder="Search name/roll..."
                className="bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg pl-8 pr-2.5 py-1.5"
              />
            </div>
            <select
              value={classFilter}
              onChange={(e) => {
                setClassFilter(e.target.value);
                reload(search, e.target.value);
              }}
              className="bg-slate-50 dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg px-2.5 py-1.5"
            >
              <option value="">All Classes</option>
              {classes.map((c) => (
                <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
              ))}
            </select>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="bg-slate-100 dark:bg-slate-950 text-slate-600 dark:text-slate-400 uppercase">
              <tr>
                <th className="py-2.5 px-3">Roll</th>
                <th className="py-2.5 px-3">Student</th>
                <th className="py-2.5 px-3">Class</th>
                <th className="py-2.5 px-3">Phone</th>
                <th className="py-2.5 px-3 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-200 dark:divide-slate-800">
              {students.map((s) => (
                <tr key={s.id}>
                  <td className="py-2.5 px-3 font-mono font-bold text-indigo-600 dark:text-indigo-400">{s.roll_number}</td>
                  <td className="py-2.5 px-3">
                    <div className="flex items-center gap-2">
                      <Avatar src={s.avatar_url} name={s.user?.name} size="sm" />
                      <div>
                        <p className="font-semibold text-slate-900 dark:text-white">{s.user?.name}</p>
                        <p className="text-[11px] text-slate-500">{s.user?.email}</p>
                      </div>
                    </div>
                  </td>
                  <td className="py-2.5 px-3">{s.class?.name} - {s.class?.section}</td>
                  <td className="py-2.5 px-3 font-mono">{s.guardian_phone}</td>
                  <td className="py-2.5 px-3 text-right space-x-1">
                    <button
                      type="button"
                      onClick={() => {
                        setEditingId(s.id);
                        setForm({
                          name: s.user?.name || '',
                          email: s.user?.email || '',
                          password: '',
                          class_id: String(s.class_id),
                          roll_number: s.roll_number,
                          guardian_phone: s.guardian_phone,
                          blood_group: s.blood_group || 'A+',
                          avatar_url: s.avatar_url || '',
                        });
                      }}
                      className="p-1.5 bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 text-indigo-600 dark:text-indigo-400 rounded"
                    >
                      <Pencil size={13} />
                    </button>
                    <button
                      type="button"
                      onClick={() => handleDelete(s)}
                      className="p-1.5 bg-red-50 hover:bg-red-100 dark:bg-red-500/15 text-red-600 dark:text-red-400 rounded"
                    >
                      <Trash2 size={13} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 h-fit space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="font-bold text-base text-slate-900 dark:text-white flex items-center gap-1.5">
            <PlusCircle size={17} className="text-indigo-600 dark:text-indigo-400" />
            <span>{editingId ? 'Edit Student' : 'Enroll Student'}</span>
          </h3>
          {editingId && (
            <button
              type="button"
              onClick={() => {
                setEditingId(null);
                setForm({ ...EMPTY, class_id: classes[0]?.id ? String(classes[0].id) : '' });
              }}
              className="text-xs text-slate-500 underline"
            >
              Cancel Edit
            </button>
          )}
        </div>

        <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

        <form onSubmit={handleSave} className="space-y-3 text-xs">
          <input
            type="text"
            required
            placeholder="Full Name"
            value={form.name}
            onChange={(e) => setForm({ ...form, name: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
          />
          <input
            type="email"
            required
            placeholder="Email Address"
            value={form.email}
            onChange={(e) => setForm({ ...form, email: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
          />
          <div className="grid grid-cols-2 gap-2">
            <select
              value={form.class_id}
              onChange={(e) => setForm({ ...form, class_id: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            >
              {classes.map((c) => (
                <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
              ))}
            </select>
            <input
              type="text"
              required
              placeholder="Roll No"
              value={form.roll_number}
              onChange={(e) => setForm({ ...form, roll_number: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              required
              placeholder="Guardian Phone"
              value={form.guardian_phone}
              onChange={(e) => setForm({ ...form, guardian_phone: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
            <select
              value={form.blood_group}
              onChange={(e) => setForm({ ...form, blood_group: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            >
              {['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-'].map((b) => (
                <option key={b} value={b}>{b}</option>
              ))}
            </select>
          </div>
          {!editingId && (
            <input
              type="text"
              required
              minLength={6}
              placeholder="Temporary Password"
              value={form.password}
              onChange={(e) => setForm({ ...form, password: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5 font-mono"
            />
          )}
          <ImageUploadField label="Student Photo" value={form.avatar_url} onChange={(url) => setForm({ ...form, avatar_url: url })} />
          <button type="submit" className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
            {editingId ? 'Update Student' : 'Enroll Student'}
          </button>
        </form>
      </div>
    </div>
  );
}
