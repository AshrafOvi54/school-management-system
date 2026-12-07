import { useEffect, useState } from 'react';
import { PlusCircle, Pencil, Trash2 } from 'lucide-react';
import API from '../../api';
import { AlertBox, Avatar } from '../CommonUI';
import ImageUploadField from '../ImageUploadField';

const EMPTY = {
  name: '',
  email: '',
  password: 'teacherpass123',
  designation: 'Assistant Teacher',
  qualification: '',
  subject_specialty: '',
  experience_years: 1,
  phone: '',
  bio: '',
  avatar_url: '',
};

// AdminTeachers: শিক্ষকদের প্রোফাইল দেখা, যোগ, এডিট ও ডিলিট করার সহজ কম্পোনেন্ট
export default function AdminTeachers({ onChanged }) {
  const [teachers, setTeachers] = useState([]);
  const [form, setForm] = useState(EMPTY);
  const [editingId, setEditingId] = useState(null);
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reload = async () => {
    const res = await API.get('/teachers');
    setTeachers(res.data.teachers || []);
  };

  useEffect(() => {
    let active = true;
    API.get('/teachers').then((res) => {
      if (active) setTeachers(res.data.teachers || []);
    });
    return () => {
      active = false;
    };
  }, []);

  const handleSave = async (e) => {
    e.preventDefault();
    setMsg({ type: 'success', text: '' });
    try {
      const payload = { ...form, experience_years: Number(form.experience_years) || 0 };
      if (editingId) {
        delete payload.password;
        await API.put(`/admin/teachers/${editingId}`, payload);
        setMsg({ type: 'success', text: 'Teacher updated!' });
      } else {
        await API.post('/admin/teachers', payload);
        setMsg({ type: 'success', text: 'Teacher created!' });
      }
      setEditingId(null);
      setForm(EMPTY);
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to save teacher' });
    }
  };

  const handleDelete = async (t) => {
    if (!window.confirm(`Remove teacher "${t.name}"?`)) return;
    try {
      await API.delete(`/admin/teachers/${t.id}`);
      setMsg({ type: 'success', text: 'Teacher removed!' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to remove teacher' });
    }
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div className="lg:col-span-2 grid grid-cols-1 sm:grid-cols-2 gap-4 h-fit">
        {teachers.map((t) => (
          <div key={t.id} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-4 space-y-2">
            <div className="flex items-start justify-between gap-2">
              <div className="flex items-center gap-3 min-w-0">
                <Avatar src={t.avatar_url} name={t.name} />
                <div className="min-w-0">
                  <h4 className="font-bold text-sm text-slate-900 dark:text-white truncate">{t.name}</h4>
                  <p className="text-xs text-indigo-600 dark:text-indigo-400 font-semibold truncate">{t.designation}</p>
                  <p className="text-[11px] text-slate-500 truncate">{t.email}</p>
                </div>
              </div>
              <div className="flex gap-1 shrink-0">
                <button
                  type="button"
                  onClick={() => {
                    setEditingId(t.id);
                    setForm({
                      name: t.name,
                      email: t.email,
                      password: '',
                      designation: t.designation || '',
                      qualification: t.qualification || '',
                      subject_specialty: t.subject_specialty || '',
                      experience_years: t.experience_years || 1,
                      phone: t.phone || '',
                      bio: t.bio || '',
                      avatar_url: t.avatar_url || '',
                    });
                  }}
                  className="p-1.5 bg-slate-100 dark:bg-slate-800 text-indigo-600 dark:text-indigo-400 rounded"
                >
                  <Pencil size={13} />
                </button>
                <button
                  type="button"
                  onClick={() => handleDelete(t)}
                  className="p-1.5 bg-red-50 dark:bg-red-500/15 text-red-600 dark:text-red-400 rounded"
                >
                  <Trash2 size={13} />
                </button>
              </div>
            </div>
            {t.subject_specialty && <p className="text-xs text-emerald-600 dark:text-emerald-400 font-medium">{t.subject_specialty}</p>}
            {t.qualification && <p className="text-xs text-slate-500">{t.qualification}</p>}
            <p className="text-xs text-slate-600 dark:text-slate-400">{t.bio || 'No bio added.'}</p>
          </div>
        ))}
      </div>

      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 h-fit space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="font-bold text-base text-slate-900 dark:text-white flex items-center gap-1.5">
            <PlusCircle size={17} className="text-indigo-600 dark:text-indigo-400" />
            <span>{editingId ? 'Edit Teacher' : 'Appoint Teacher'}</span>
          </h3>
          {editingId && (
            <button
              type="button"
              onClick={() => {
                setEditingId(null);
                setForm(EMPTY);
              }}
              className="text-xs text-slate-500 underline"
            >
              Cancel
            </button>
          )}
        </div>

        <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

        <form onSubmit={handleSave} className="space-y-2.5 text-xs">
          <input
            type="text"
            required
            placeholder="Teacher Name"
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
            <input
              type="text"
              placeholder="Designation"
              value={form.designation}
              onChange={(e) => setForm({ ...form, designation: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
            <input
              type="text"
              placeholder="Subject Specialty"
              value={form.subject_specialty}
              onChange={(e) => setForm({ ...form, subject_specialty: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              placeholder="Qualification (M.Sc)"
              value={form.qualification}
              onChange={(e) => setForm({ ...form, qualification: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
            <input
              type="number"
              min={0}
              placeholder="Exp Years"
              value={form.experience_years}
              onChange={(e) => setForm({ ...form, experience_years: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
            />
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
          <textarea
            rows={2}
            placeholder="Short Bio"
            value={form.bio}
            onChange={(e) => setForm({ ...form, bio: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2.5"
          />
          <ImageUploadField label="Teacher Photo" value={form.avatar_url} onChange={(url) => setForm({ ...form, avatar_url: url })} />
          <button type="submit" className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
            {editingId ? 'Save Profile' : 'Create Teacher'}
          </button>
        </form>
      </div>
    </div>
  );
}
