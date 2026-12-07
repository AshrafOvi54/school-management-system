import { useEffect, useState } from 'react';
import API from '../api';
import Navbar from '../components/Navbar';
import AdminTeacherAttendance from '../components/admin/AdminTeacherAttendance';
import AdminRoutine from '../components/admin/AdminRoutine';
import AdminStudents from '../components/admin/AdminStudents';
import AdminTeachers from '../components/admin/AdminTeachers';
import AdminClassesSubjects from '../components/admin/AdminClassesSubjects';
import AdminAdmissionsAndSupport from '../components/admin/AdminAdmissionsAndSupport';
import AdminNoticesAndSettings from '../components/admin/AdminNoticesAndSettings';

const TABS = [
  { id: 'overview', label: 'Overview' },
  { id: 'students', label: 'Students' },
  { id: 'teachers', label: 'Teachers' },
  { id: 'teacher_att', label: 'Teacher Attendance' },
  { id: 'routine', label: 'Class Routine' },
  { id: 'classes', label: 'Classes 1–10 & Exams' },
  { id: 'inbox', label: 'Admissions & Helpline' },
  { id: 'settings', label: 'Notices & School Info' },
];

// AdminPortal: সহজ ট্যাব-ভিত্তিক অ্যাডমিন প্যানেল (শিক্ষক হাজিরা ও ক্লাস রুটিনসহ)
export default function AdminPortal({ user, onLogout, darkMode, onToggleTheme }) {
  const [tab, setTab] = useState('overview');
  const [stats, setStats] = useState(null);

  const loadStats = async () => {
    const res = await API.get('/admin/dashboard-stats');
    setStats(res.data);
  };

  useEffect(() => {
    let active = true;
    API.get('/admin/dashboard-stats').then((res) => {
      if (active) setStats(res.data);
    });
    return () => {
      active = false;
    };
  }, []);

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950">
      <Navbar user={user} onLogout={onLogout} darkMode={darkMode} onToggleTheme={onToggleTheme} />

      <div className="bg-white dark:bg-slate-900 border-b border-slate-200 dark:border-slate-800">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 py-2.5 flex items-center gap-2 overflow-x-auto text-xs">
          {TABS.map((t) => (
            <button
              key={t.id}
              type="button"
              onClick={() => setTab(t.id)}
              className={`px-3.5 py-2 rounded-lg font-semibold shrink-0 transition ${
                tab === t.id
                  ? 'bg-indigo-600 text-white'
                  : 'text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800'
              }`}
            >
              {t.label}
            </button>
          ))}
        </div>
      </div>

      <main className="flex-1 max-w-7xl mx-auto w-full p-4 sm:p-6 space-y-6">
        {tab === 'overview' && (
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            {[
              { label: 'Total Students', val: stats?.total_students ?? 0 },
              { label: 'Total Teachers', val: stats?.total_teachers ?? 0 },
              { label: 'Classes / Subjects', val: `${stats?.total_classes ?? 0} / ${stats?.total_subjects ?? 0}` },
              { label: "Today's Student Attendance", val: `${Number(stats?.today_attendance_percentage || 0).toFixed(0)}%` },
              { label: 'Pending Admissions', val: stats?.pending_admissions ?? 0 },
              { label: 'Open Helpline Tickets', val: stats?.open_tickets ?? 0 },
              { label: 'Total Exams', val: stats?.total_exams ?? 0 },
              { label: 'Total Homework', val: stats?.total_homework ?? 0 },
            ].map((card) => (
              <div key={card.label} className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5">
                <p className="text-xs text-slate-500 dark:text-slate-400 font-semibold uppercase">{card.label}</p>
                <p className="text-2xl font-extrabold text-slate-900 dark:text-white mt-1.5">{stats ? card.val : '...'}</p>
              </div>
            ))}
          </div>
        )}

        {tab === 'students' && <AdminStudents onChanged={loadStats} />}
        {tab === 'teachers' && <AdminTeachers onChanged={loadStats} />}
        {tab === 'teacher_att' && <AdminTeacherAttendance />}
        {tab === 'routine' && <AdminRoutine />}
        {tab === 'classes' && <AdminClassesSubjects onChanged={loadStats} />}
        {tab === 'inbox' && <AdminAdmissionsAndSupport onChanged={loadStats} />}
        {tab === 'settings' && <AdminNoticesAndSettings />}
      </main>
    </div>
  );
}
