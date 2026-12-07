import { useEffect, useState } from 'react';
import { Trash2 } from 'lucide-react';
import API from '../../api';
import { AlertBox } from '../CommonUI';
import ImageUploadField from '../ImageUploadField';

// AdminNoticesAndSettings: নোটিশ পাবলিশ/ডিলিট এবং স্কুলের নাম, ইতিহাস ও ব্যানার ছবি এডিট করার কম্পোনেন্ট
export default function AdminNoticesAndSettings() {
  const [notices, setNotices] = useState([]);
  const [noticeForm, setNoticeForm] = useState({ title: '', content: '', target_role: 'all' });
  const [school, setSchool] = useState({
    name: '',
    tagline: '',
    established_year: '',
    history: '',
    address: '',
    email: '',
    helpline_phone: '',
    helpline_hours: '',
    banner_url: '',
    facilities: [],
  });
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reloadNotices = async () => {
    const res = await API.get('/notices');
    setNotices(res.data.notices || []);
  };

  useEffect(() => {
    let active = true;
    Promise.all([API.get('/notices'), API.get('/school-profile')]).then(([nRes, sRes]) => {
      if (!active) return;
      setNotices(nRes.data.notices || []);
      if (sRes.data.school) setSchool(sRes.data.school);
    });
    return () => {
      active = false;
    };
  }, []);

  const publishNotice = async (e) => {
    e.preventDefault();
    try {
      await API.post('/admin/notices', noticeForm);
      setMsg({ type: 'success', text: 'Notice published!' });
      setNoticeForm({ title: '', content: '', target_role: 'all' });
      reloadNotices();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to post notice' });
    }
  };

  const saveSchool = async (e) => {
    e.preventDefault();
    try {
      await API.put('/admin/school-profile', school);
      setMsg({ type: 'success', text: 'School settings updated!' });
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to update settings' });
    }
  };

  return (
    <div className="space-y-6">
      <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-4">
          <h3 className="font-bold text-base text-slate-900 dark:text-white">Notices Hub</h3>
          <form onSubmit={publishNotice} className="space-y-2.5 text-xs">
            <div className="grid grid-cols-2 gap-2">
              <input
                type="text"
                required
                placeholder="Notice Title"
                value={noticeForm.title}
                onChange={(e) => setNoticeForm({ ...noticeForm, title: e.target.value })}
                className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
              />
              <select
                value={noticeForm.target_role}
                onChange={(e) => setNoticeForm({ ...noticeForm, target_role: e.target.value })}
                className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
              >
                <option value="all">All (Public + Staff + Students)</option>
                <option value="student">Students Only</option>
                <option value="teacher">Teachers Only</option>
              </select>
            </div>
            <textarea
              rows={2}
              required
              placeholder="Notice Details..."
              value={noticeForm.content}
              onChange={(e) => setNoticeForm({ ...noticeForm, content: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
            <button type="submit" className="px-4 py-2 bg-indigo-600 hover:bg-indigo-700 text-white font-semibold rounded-lg">
              Publish Notice
            </button>
          </form>

          <div className="space-y-2 text-xs">
            {notices.map((n) => (
              <div key={n.id} className="p-3 bg-slate-50 dark:bg-slate-950 rounded-lg flex items-start justify-between gap-2">
                <div>
                  <p className="font-bold text-slate-900 dark:text-white">
                    {n.title} <span className="text-[10px] text-indigo-600 dark:text-indigo-400 uppercase">({n.target_role})</span>
                  </p>
                  <p className="text-slate-600 dark:text-slate-400">{n.content}</p>
                </div>
                <button
                  type="button"
                  onClick={async () => {
                    await API.delete(`/admin/notices/${n.id}`);
                    reloadNotices();
                  }}
                  className="text-red-500 shrink-0"
                >
                  <Trash2 size={14} />
                </button>
              </div>
            ))}
          </div>
        </div>

        <form onSubmit={saveSchool} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-3 text-xs h-fit">
          <h3 className="font-bold text-base text-slate-900 dark:text-white">Public School Settings</h3>
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              required
              placeholder="School Name"
              value={school.name}
              onChange={(e) => setSchool({ ...school, name: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
            <input
              type="text"
              placeholder="Established Year"
              value={school.established_year}
              onChange={(e) => setSchool({ ...school, established_year: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
          <input
            type="text"
            placeholder="Tagline"
            value={school.tagline}
            onChange={(e) => setSchool({ ...school, tagline: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          />
          <textarea
            rows={3}
            placeholder="School History"
            value={school.history}
            onChange={(e) => setSchool({ ...school, history: e.target.value })}
            className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
          />
          <div className="grid grid-cols-2 gap-2">
            <input
              type="text"
              placeholder="Helpline Phone"
              value={school.helpline_phone}
              onChange={(e) => setSchool({ ...school, helpline_phone: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
            <input
              type="text"
              placeholder="Helpline Hours"
              value={school.helpline_hours}
              onChange={(e) => setSchool({ ...school, helpline_hours: e.target.value })}
              className="w-full bg-white dark:bg-slate-950 border border-slate-300 dark:border-slate-700 rounded-lg p-2"
            />
          </div>
          <ImageUploadField label="Campus Banner Photo" value={school.banner_url} onChange={(url) => setSchool({ ...school, banner_url: url })} />
          <button type="submit" className="w-full py-2.5 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold rounded-lg">
            Save School Profile
          </button>
        </form>
      </div>
    </div>
  );
}
