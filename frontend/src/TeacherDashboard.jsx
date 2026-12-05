import React, { useState, useEffect } from 'react';
import API from './api';
import { 
  CheckSquare, Edit3, BookOpen, Bell, LogOut, School, 
  CheckCircle2, AlertCircle, RefreshCw, Users 
} from 'lucide-react';

export default function TeacherDashboard({ user, onLogout }) {
  const [activeTab, setActiveTab] = useState('attendance');
  const [classes, setClasses] = useState([]);
  const [students, setStudents] = useState([]);
  const [subjects, setSubjects] = useState([]);
  const [exams, setExams] = useState([]);
  const [notices, setNotices] = useState([]);
  const [loading, setLoading] = useState(true);

  const [attClassId, setAttClassId] = useState('');
  const [attDate, setAttDate] = useState(new Date().toISOString().split('T')[0]);
  const [attendanceRecords, setAttendanceRecords] = useState({});
  const [attMsg, setAttMsg] = useState('');
  const [attLoading, setAttLoading] = useState(false);

  const [markData, setMarkData] = useState({ exam_id: '', student_id: '', subject_id: '', marks_obtained: '' });
  const [markMsg, setMarkMsg] = useState('');

  const fetchData = async () => {
    setLoading(true);
    try {
      const [classesRes, studentsRes, subjectsRes, examsRes, noticesRes] = await Promise.all([
        API.get('/classes'),
        API.get('/students'),
        API.get('/subjects').catch(() => ({ data: { subjects: [] } })),
        API.get('/exams').catch(() => ({ data: { exams: [] } })),
        API.get('/notices')
      ]);

      const cls = classesRes.data.classes || [];
      setClasses(cls);
      if (cls.length > 0 && !attClassId) setAttClassId(cls[0].id);

      const studs = studentsRes.data.students || [];
      setStudents(studs);
      if (studs.length > 0 && !markData.student_id) setMarkData(prev => ({ ...prev, student_id: studs[0].id }));

      const subs = subjectsRes.data.subjects || [];
      setSubjects(subs);
      if (subs.length > 0 && !markData.subject_id) setMarkData(prev => ({ ...prev, subject_id: subs[0].id }));

      const exms = examsRes.data.exams || [];
      setExams(exms);
      if (exms.length > 0 && !markData.exam_id) setMarkData(prev => ({ ...prev, exam_id: exms[0].id }));

      setNotices(noticesRes.data.notices || []);
    } catch (err) {
      console.error("Failed to load teacher portal data", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const classStudents = students.filter(s => String(s.class_id) === String(attClassId));

  useEffect(() => {
    const initialRecords = {};
    classStudents.forEach(s => { initialRecords[s.id] = 'present'; });
    setAttendanceRecords(initialRecords);
  }, [attClassId, students]);

  const toggleAttendance = (studentId, status) => {
    setAttendanceRecords(prev => ({ ...prev, [studentId]: status }));
  };

  const markAllPresent = () => {
    const updated = {};
    classStudents.forEach(s => { updated[s.id] = 'present'; });
    setAttendanceRecords(updated);
  };

  const handleSaveAttendance = async () => {
    setAttLoading(true);
    setAttMsg('');
    try {
      const records = Object.keys(attendanceRecords).map(id => ({
        student_id: Number(id),
        status: attendanceRecords[id]
      }));

      const res = await API.post('/attendance/mark', {
        class_id: Number(attClassId),
        date: attDate,
        records
      });

      setAttMsg(`Attendance recorded successfully! Absent: ${res.data.absent_count} (Parent alert dispatched).`);
    } catch (err) {
      setAttMsg(err.response?.data?.error || 'Failed to submit attendance');
    } finally {
      setAttLoading(false);
    }
  };

  const handleSaveMarks = async (e) => {
    e.preventDefault();
    setMarkMsg('');
    try {
      await API.post('/marks/submit', {
        exam_id: Number(markData.exam_id),
        student_id: Number(markData.student_id),
        subject_id: Number(markData.subject_id),
        marks_obtained: parseFloat(markData.marks_obtained)
      });
      setMarkMsg('Marks saved! Grade and GPA updated automatically.');
      setMarkData(prev => ({ ...prev, marks_obtained: '' }));
    } catch (err) {
      setMarkMsg(err.response?.data?.error || 'Failed to submit marks');
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col">
      <header className="bg-slate-900 border-b border-slate-800 px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="p-2 bg-indigo-600/20 text-indigo-400 rounded-xl">
            <School size={28} />
          </div>
          <div>
            <h1 className="text-xl font-bold text-white tracking-wide">Teacher Academic Workspace</h1>
            <p className="text-xs text-slate-400">Faculty Portal • Instructor: {user.name}</p>
          </div>
        </div>

        <div className="flex items-center gap-4">
          <div className="text-right hidden sm:block">
            <p className="text-sm font-semibold text-white">{user.name}</p>
            <span className="text-xs px-2 py-0.5 bg-emerald-500/20 text-emerald-400 rounded-full font-mono uppercase">
              Instructor / Teacher
            </span>
          </div>
          <button
            onClick={onLogout}
            className="flex items-center gap-2 px-4 py-2 bg-red-600/20 hover:bg-red-600/30 text-red-400 rounded-xl text-sm font-semibold transition"
          >
            <LogOut size={16} />
            <span>Logout</span>
          </button>
        </div>
      </header>

      <div className="bg-slate-900/60 border-b border-slate-800 px-6 py-2 flex items-center gap-3">
        <button
          onClick={() => setActiveTab('attendance')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition flex items-center gap-2 ${
            activeTab === 'attendance' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          <CheckSquare size={16} />
          <span>Take Attendance</span>
        </button>
        <button
          onClick={() => setActiveTab('marks')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition flex items-center gap-2 ${
            activeTab === 'marks' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          <Edit3 size={16} />
          <span>Marks Entry</span>
        </button>
        <button
          onClick={() => setActiveTab('classes')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition flex items-center gap-2 ${
            activeTab === 'classes' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          <BookOpen size={16} />
          <span>My Classes & Students</span>
        </button>
        <button
          onClick={() => setActiveTab('notices')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition flex items-center gap-2 ${
            activeTab === 'notices' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          <Bell size={16} />
          <span>Notice Board</span>
        </button>
      </div>

      <main className="flex-1 p-6 max-w-6xl w-full mx-auto">
        {loading ? (
          <div className="py-20 text-center text-slate-400 flex items-center justify-center gap-3">
            <RefreshCw size={24} className="animate-spin" />
            <span>Loading academic workspace...</span>
          </div>
        ) : (
          <>
            {activeTab === 'attendance' && (
              <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
                  <div>
                    <h3 className="text-lg font-bold text-white flex items-center gap-2">
                      <CheckSquare size={20} className="text-emerald-400" />
                      <span>Class Roll Call</span>
                    </h3>
                    <p className="text-xs text-slate-400 mt-1">Select your class and date to take attendance.</p>
                  </div>

                  <div className="flex flex-wrap items-center gap-3">
                    <select
                      value={attClassId}
                      onChange={(e) => setAttClassId(e.target.value)}
                      className="bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-xs text-white"
                    >
                      {classes.map(c => (
                        <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
                      ))}
                    </select>

                    <input
                      type="date"
                      value={attDate}
                      onChange={(e) => setAttDate(e.target.value)}
                      className="bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-xs text-white"
                    />

                    <button
                      type="button"
                      onClick={markAllPresent}
                      className="px-3 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 text-xs rounded-lg transition"
                    >
                      Mark All Present
                    </button>
                  </div>
                </div>

                {attMsg && (
                  <div className="p-3 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded-xl mb-4 text-xs font-semibold flex items-center gap-2">
                    <CheckCircle2 size={16} />
                    <span>{attMsg}</span>
                  </div>
                )}

                {classStudents.length === 0 ? (
                  <div className="p-8 text-center text-slate-500 bg-slate-950/40 rounded-xl border border-slate-800/80">
                    <Users size={32} className="mx-auto mb-2 opacity-40" />
                    <p>No students enrolled in this class yet.</p>
                  </div>
                ) : (
                  <div className="space-y-4">
                    <div className="overflow-x-auto">
                      <table className="w-full text-left text-sm">
                        <thead className="bg-slate-950 text-slate-400 uppercase text-xs">
                          <tr>
                            <th className="py-3 px-4 rounded-l-lg">Roll</th>
                            <th className="py-3 px-4">Student Name</th>
                            <th className="py-3 px-4">Guardian Phone</th>
                            <th className="py-3 px-4 rounded-r-lg text-right">Status</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-800 text-slate-300">
                          {classStudents.map(s => {
                            const currentStatus = attendanceRecords[s.id] || 'present';
                            return (
                              <tr key={s.id} className="hover:bg-slate-800/40 transition">
                                <td className="py-3 px-4 font-mono font-bold text-indigo-400">{s.roll_number}</td>
                                <td className="py-3 px-4 font-semibold text-white">{s.user?.name}</td>
                                <td className="py-3 px-4 font-mono text-slate-400">{s.guardian_phone}</td>
                                <td className="py-3 px-4 text-right">
                                  <div className="inline-flex rounded-lg border border-slate-800 bg-slate-950 p-1">
                                    <button
                                      type="button"
                                      onClick={() => toggleAttendance(s.id, 'present')}
                                      className={`px-3 py-1 rounded text-xs font-semibold transition ${
                                        currentStatus === 'present' ? 'bg-emerald-600 text-white shadow' : 'text-slate-400 hover:text-white'
                                      }`}
                                    >
                                      Present
                                    </button>
                                    <button
                                      type="button"
                                      onClick={() => toggleAttendance(s.id, 'absent')}
                                      className={`px-3 py-1 rounded text-xs font-semibold transition ${
                                        currentStatus === 'absent' ? 'bg-red-600 text-white shadow' : 'text-slate-400 hover:text-white'
                                      }`}
                                    >
                                      Absent
                                    </button>
                                  </div>
                                </td>
                              </tr>
                            );
                          })}
                        </tbody>
                      </table>
                    </div>

                    <div className="flex justify-end pt-2">
                      <button
                        type="button"
                        disabled={attLoading}
                        onClick={handleSaveAttendance}
                        className="px-6 py-2.5 bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold rounded-lg shadow-lg shadow-emerald-600/30 transition disabled:opacity-50"
                      >
                        {attLoading ? 'Saving...' : 'Submit Attendance (Save to DB)'}
                      </button>
                    </div>
                  </div>
                )}
              </div>
            )}

            {activeTab === 'marks' && (
              <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                <h3 className="text-lg font-bold text-white mb-2 flex items-center gap-2">
                  <Edit3 size={20} className="text-amber-400" />
                  <span>Exam Marks Entry</span>
                </h3>
                <p className="text-xs text-slate-400 mb-6">Input marks for students. Backend automatically computes GPA and Grade.</p>

                {markMsg && (
                  <div className="p-3 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded-xl mb-4 text-xs font-semibold">
                    {markMsg}
                  </div>
                )}

                <form onSubmit={handleSaveMarks} className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 text-xs">
                  <div>
                    <label className="block text-slate-400 mb-1">Select Exam</label>
                    <select
                      value={markData.exam_id}
                      onChange={(e) => setMarkData({...markData, exam_id: e.target.value})}
                      className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white"
                    >
                      {exams.length === 0 ? <option value="1">Annual Exam 2026</option> : exams.map(x => (
                        <option key={x.id} value={x.id}>{x.name}</option>
                      ))}
                    </select>
                  </div>

                  <div>
                    <label className="block text-slate-400 mb-1">Select Subject</label>
                    <select
                      value={markData.subject_id}
                      onChange={(e) => setMarkData({...markData, subject_id: e.target.value})}
                      className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white"
                    >
                      {subjects.length === 0 ? <option value="1">General Math (MATH101)</option> : subjects.map(b => (
                        <option key={b.id} value={b.id}>{b.name} ({b.code})</option>
                      ))}
                    </select>
                  </div>

                  <div>
                    <label className="block text-slate-400 mb-1">Select Student</label>
                    <select
                      value={markData.student_id}
                      onChange={(e) => setMarkData({...markData, student_id: e.target.value})}
                      className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white"
                    >
                      {students.map(s => (
                        <option key={s.id} value={s.id}>{s.roll_number} - {s.user?.name}</option>
                      ))}
                    </select>
                  </div>

                  <div>
                    <label className="block text-slate-400 mb-1">Marks (out of 100)</label>
                    <div className="flex gap-2">
                      <input
                        type="number" step="0.5" min="0" max="100" required placeholder="85"
                        value={markData.marks_obtained}
                        onChange={(e) => setMarkData({...markData, marks_obtained: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white font-mono"
                      />
                      <button
                        type="submit"
                        className="px-4 py-2.5 bg-amber-600 hover:bg-amber-500 text-white font-semibold rounded-lg shrink-0 transition"
                      >
                        Submit
                      </button>
                    </div>
                  </div>
                </form>
              </div>
            )}

            {activeTab === 'classes' && (
              <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                  <BookOpen size={20} className="text-emerald-400" />
                  <span>Academic Classes & Room Allocation</span>
                </h3>
                <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-4">
                  {classes.map(c => {
                    const count = students.filter(s => s.class_id === c.id).length;
                    return (
                      <div key={c.id} className="p-4 bg-slate-950 border border-slate-800 rounded-xl">
                        <div className="flex items-center justify-between">
                          <h4 className="font-bold text-white text-base">{c.name}</h4>
                          <span className="text-xs px-2 py-0.5 bg-indigo-500/20 text-indigo-400 rounded">Sec: {c.section}</span>
                        </div>
                        <p className="text-xs text-slate-400 mt-2">Room: <span className="text-white font-mono">{c.room_no || 'TBA'}</span></p>
                        <p className="text-xs text-slate-500 mt-1">Enrolled: {count} students</p>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}

            {activeTab === 'notices' && (
              <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6 space-y-4">
                <h3 className="text-lg font-bold text-white mb-2 flex items-center gap-2">
                  <Bell size={20} className="text-amber-400" />
                  <span>Faculty & School Notices</span>
                </h3>
                {notices.map((n) => (
                  <div key={n.id} className="p-4 bg-slate-950 border border-slate-800 rounded-xl">
                    <div className="flex items-center justify-between">
                      <h4 className="font-bold text-white">{n.title}</h4>
                      <span className="text-xs px-2 py-0.5 bg-slate-800 text-slate-400 rounded uppercase font-mono">{n.target_role}</span>
                    </div>
                    <p className="text-slate-300 text-sm mt-1">{n.content}</p>
                    <p className="text-xs text-slate-500 mt-2">Date: {new Date(n.created_at).toLocaleDateString()}</p>
                  </div>
                ))}
              </div>
            )}
          </>
        )}
      </main>
    </div>
  );
}
