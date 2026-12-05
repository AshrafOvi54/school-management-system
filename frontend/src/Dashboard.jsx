import React, { useState, useEffect } from 'react';
import API from './api';
import { 
  Users, BookOpen, Calendar, Award, Bell, PlusCircle, 
  LogOut, School, CheckCircle2, AlertCircle, RefreshCw, UserCheck, CheckSquare, Edit3 
} from 'lucide-react';

export default function Dashboard({ user, onLogout }) {
  const [activeTab, setActiveTab] = useState('overview');
  const [stats, setStats] = useState(null);
  const [students, setStudents] = useState([]);
  const [teachers, setTeachers] = useState([]);
  const [classes, setClasses] = useState([]);
  const [subjects, setSubjects] = useState([]);
  const [exams, setExams] = useState([]);
  const [notices, setNotices] = useState([]);
  const [loading, setLoading] = useState(true);

  const [newClass, setNewClass] = useState({ name: '', section: '', room_no: '' });
  const [classMsg, setClassMsg] = useState('');
  const [showClassModal, setShowClassModal] = useState(false);

  const [newStudent, setNewStudent] = useState({
    name: '', email: '', password: 'studentpass123', class_id: '', 
    roll_number: '', guardian_phone: '', blood_group: 'A+'
  });
  const [studentMsg, setStudentMsg] = useState('');

  const [newTeacher, setNewTeacher] = useState({ name: '', email: '', password: 'teacherpass123' });
  const [teacherMsg, setTeacherMsg] = useState('');

  const [attClassId, setAttClassId] = useState('');
  const [attDate, setAttDate] = useState(new Date().toISOString().split('T')[0]);
  const [attendanceRecords, setAttendanceRecords] = useState({});
  const [attMsg, setAttMsg] = useState('');
  const [attLoading, setAttLoading] = useState(false);

  const [markData, setMarkData] = useState({ exam_id: '', student_id: '', subject_id: '', marks_obtained: '' });
  const [markMsg, setMarkMsg] = useState('');

  const [newNotice, setNewNotice] = useState({ title: '', content: '', target_role: 'all' });
  const [noticeMsg, setNoticeMsg] = useState('');

  const fetchData = async () => {
    setLoading(true);
    try {
      const [statsRes, studentsRes, classesRes, noticesRes, teachersRes, subjectsRes, examsRes] = await Promise.all([
        API.get('/admin/dashboard-stats'),
        API.get('/students'),
        API.get('/classes'),
        API.get('/notices'),
        API.get('/teachers'),
        API.get('/subjects').catch(() => ({ data: { subjects: [] } })),
        API.get('/exams').catch(() => ({ data: { exams: [] } }))
      ]);

      setStats(statsRes.data);
      const studs = studentsRes.data.students || [];
      setStudents(studs);
      
      const cls = classesRes.data.classes || [];
      setClasses(cls);
      if (cls.length > 0) {
        if (!newStudent.class_id) setNewStudent(prev => ({ ...prev, class_id: cls[0].id }));
        if (!attClassId) setAttClassId(cls[0].id);
      }

      setNotices(noticesRes.data.notices || []);
      setTeachers(teachersRes.data.teachers || []);
      
      const subs = subjectsRes.data.subjects || [];
      setSubjects(subs);
      const exms = examsRes.data.exams || [];
      setExams(exms);

      if (exms.length > 0 && !markData.exam_id) setMarkData(prev => ({ ...prev, exam_id: exms[0].id }));
      if (subs.length > 0 && !markData.subject_id) setMarkData(prev => ({ ...prev, subject_id: subs[0].id }));
      if (studs.length > 0 && !markData.student_id) setMarkData(prev => ({ ...prev, student_id: studs[0].id }));

    } catch (err) {
      console.error("Failed to load dashboard data", err);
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
    classStudents.forEach(s => {
      initialRecords[s.id] = 'present';
    });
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

      setAttMsg(`Attendance saved! Absent count: ${res.data.absent_count} (Parent alerts dispatched via Go Goroutine).`);
      fetchData();
    } catch (err) {
      setAttMsg(err.response?.data?.error || 'Failed to record attendance');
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
      setMarkMsg('Marks recorded successfully! Report card generated.');
      setMarkData(prev => ({ ...prev, marks_obtained: '' }));
      fetchData();
    } catch (err) {
      setMarkMsg(err.response?.data?.error || 'Failed to submit marks');
    }
  };

  const handleAddClass = async (e) => {
    e.preventDefault();
    setClassMsg('');
    try {
      await API.post('/admin/classes', newClass);
      setClassMsg('Class created successfully!');
      setNewClass({ name: '', section: '', room_no: '' });
      fetchData();
      setTimeout(() => setShowClassModal(false), 1200);
    } catch (err) {
      setClassMsg(err.response?.data?.error || 'Failed to create class');
    }
  };

  const handleAddStudent = async (e) => {
    e.preventDefault();
    setStudentMsg('');
    try {
      await API.post('/admin/students', {
        ...newStudent,
        class_id: Number(newStudent.class_id)
      });
      setStudentMsg('Student enrolled successfully!');
      setNewStudent({
        name: '', email: '', password: 'studentpass123', class_id: classes[0]?.id || '', 
        roll_number: '', guardian_phone: '', blood_group: 'A+'
      });
      fetchData();
    } catch (err) {
      setStudentMsg(err.response?.data?.error || 'Failed to add student');
    }
  };

  const handleAddTeacher = async (e) => {
    e.preventDefault();
    setTeacherMsg('');
    try {
      await API.post('/admin/teachers', newTeacher);
      setTeacherMsg('Teacher account created successfully!');
      setNewTeacher({ name: '', email: '', password: 'teacherpass123' });
      fetchData();
    } catch (err) {
      setTeacherMsg(err.response?.data?.error || 'Failed to add teacher');
    }
  };

  const handleAddNotice = async (e) => {
    e.preventDefault();
    setNoticeMsg('');
    try {
      await API.post('/admin/notices', newNotice);
      setNoticeMsg('Notice published successfully!');
      setNewNotice({ title: '', content: '', target_role: 'all' });
      fetchData();
    } catch (err) {
      setNoticeMsg(err.response?.data?.error || 'Failed to publish notice');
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
            <h1 className="text-xl font-bold text-white tracking-wide">School Management System</h1>
            <p className="text-xs text-slate-400">Academic Portal • Admin Control</p>
          </div>
        </div>

        <div className="flex items-center gap-4">
          <div className="text-right hidden sm:block">
            <p className="text-sm font-semibold text-white">{user.name}</p>
            <span className="text-xs px-2 py-0.5 bg-indigo-500/20 text-indigo-400 rounded-full font-mono uppercase">
              {user.role}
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

      <div className="bg-slate-900/60 border-b border-slate-800 px-6 py-2 flex items-center gap-3 overflow-x-auto">
        <button
          onClick={() => setActiveTab('overview')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition ${
            activeTab === 'overview' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          Overview & Stats
        </button>
        <button
          onClick={() => setActiveTab('students')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition ${
            activeTab === 'students' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          Students Directory
        </button>
        <button
          onClick={() => setActiveTab('teachers')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition ${
            activeTab === 'teachers' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          Teachers Directory
        </button>
        <button
          onClick={() => setActiveTab('attendance')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition flex items-center gap-2 ${
            activeTab === 'attendance' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          <CheckSquare size={16} />
          <span>Attendance & Marks</span>
        </button>
        <button
          onClick={() => setActiveTab('notices')}
          className={`px-4 py-2 rounded-xl text-sm font-medium transition ${
            activeTab === 'notices' ? 'bg-indigo-600 text-white' : 'text-slate-400 hover:text-white'
          }`}
        >
          Notices Hub
        </button>
        <button
          onClick={fetchData}
          title="Refresh Data"
          className="ml-auto p-2 text-slate-400 hover:text-white hover:bg-slate-800 rounded-lg transition"
        >
          <RefreshCw size={16} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      <main className="flex-1 p-6 max-w-7xl w-full mx-auto">
        {loading && !stats ? (
          <div className="flex items-center justify-center py-20 text-slate-400">
            <RefreshCw size={32} className="animate-spin mb-2" />
            <span className="ml-3">Loading cloud records...</span>
          </div>
        ) : (
          <>
            {activeTab === 'overview' && (
              <div className="space-y-6">
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
                  <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
                    <div className="flex items-center justify-between">
                      <p className="text-slate-400 text-xs uppercase font-bold">Total Students</p>
                      <Users className="text-blue-400" size={24} />
                    </div>
                    <h3 className="text-3xl font-extrabold text-white mt-2">{stats?.total_students || 0}</h3>
                    <p className="text-xs text-slate-500 mt-1">Enrolled across all classes</p>
                  </div>

                  <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
                    <div className="flex items-center justify-between">
                      <p className="text-slate-400 text-xs uppercase font-bold">Total Teachers</p>
                      <UserCheck className="text-indigo-400" size={24} />
                    </div>
                    <h3 className="text-3xl font-extrabold text-white mt-2">{teachers.length}</h3>
                    <p className="text-xs text-slate-500 mt-1">Faculty members</p>
                  </div>

                  <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
                    <div className="flex items-center justify-between">
                      <p className="text-slate-400 text-xs uppercase font-bold">Total Classes</p>
                      <BookOpen className="text-emerald-400" size={24} />
                    </div>
                    <h3 className="text-3xl font-extrabold text-white mt-2">{stats?.total_classes || 0}</h3>
                    <p className="text-xs text-slate-500 mt-1">Active sections & rooms</p>
                  </div>

                  <div className="bg-slate-900 border border-slate-800 p-5 rounded-2xl">
                    <div className="flex items-center justify-between">
                      <p className="text-slate-400 text-xs uppercase font-bold">Today's Attendance</p>
                      <Calendar className="text-amber-400" size={24} />
                    </div>
                    <h3 className="text-3xl font-extrabold text-white mt-2">
                      {Number(stats?.['today_attendance_rate_%'] || 0).toFixed(0)}%
                    </h3>
                    <p className="text-xs text-slate-500 mt-1">Present: {stats?.today_present || 0} • Absent: {stats?.today_absent || 0}</p>
                  </div>
                </div>

                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                    <Bell size={20} className="text-indigo-400" />
                    <span>Latest Announcements</span>
                  </h3>
                  {notices.length === 0 ? (
                    <p className="text-slate-500 text-sm">No notices published yet.</p>
                  ) : (
                    <div className="space-y-3">
                      {notices.slice(0, 3).map((n) => (
                        <div key={n.id} className="p-4 bg-slate-950/60 rounded-xl border border-slate-800/80">
                          <div className="flex items-center justify-between">
                            <h4 className="font-semibold text-white">{n.title}</h4>
                            <span className="text-xs px-2 py-0.5 bg-slate-800 text-slate-400 rounded">
                              Target: {n.target_role}
                            </span>
                          </div>
                          <p className="text-slate-400 text-sm mt-1">{n.content}</p>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </div>
            )}

            {activeTab === 'students' && (
              <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <div className="flex items-center justify-between mb-4">
                    <h3 className="text-lg font-bold text-white flex items-center gap-2">
                      <Users size={20} className="text-blue-400" />
                      <span>Enrolled Students ({students.length})</span>
                    </h3>
                    <button
                      onClick={() => setShowClassModal(true)}
                      className="px-3 py-1.5 bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold rounded-lg flex items-center gap-1.5 transition"
                    >
                      <PlusCircle size={15} />
                      <span>Add New Class</span>
                    </button>
                  </div>

                  <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                      <thead className="bg-slate-950 text-slate-400 uppercase text-xs">
                        <tr>
                          <th className="py-3 px-4 rounded-l-lg">Roll</th>
                          <th className="py-3 px-4">Name</th>
                          <th className="py-3 px-4">Class</th>
                          <th className="py-3 px-4">Guardian Contact</th>
                          <th className="py-3 px-4 rounded-r-lg">Blood</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-800 text-slate-300">
                        {students.length === 0 ? (
                          <tr><td colSpan="5" className="text-center py-6 text-slate-500">No students enrolled yet.</td></tr>
                        ) : (
                          students.map((s) => (
                            <tr key={s.id} className="hover:bg-slate-800/40 transition">
                              <td className="py-3 px-4 font-mono font-bold text-indigo-400">{s.roll_number}</td>
                              <td className="py-3 px-4">
                                <div className="font-semibold text-white">{s.user?.name}</div>
                                <div className="text-xs text-slate-500">{s.user?.email}</div>
                              </td>
                              <td className="py-3 px-4">{s.class?.name} - {s.class?.section}</td>
                              <td className="py-3 px-4 font-mono">{s.guardian_phone}</td>
                              <td className="py-3 px-4">
                                <span className="px-2 py-0.5 bg-red-500/10 text-red-400 border border-red-500/20 rounded font-semibold text-xs">
                                  {s.blood_group || 'N/A'}
                                </span>
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </div>

                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                    <PlusCircle size={20} className="text-indigo-400" />
                    <span>Enroll New Student</span>
                  </h3>

                  {classes.length === 0 && (
                    <div className="p-3 bg-amber-500/10 text-amber-400 border border-amber-500/20 rounded-xl mb-3 text-xs flex items-center gap-2">
                      <AlertCircle size={16} />
                      <span>Please create at least one class first before enrolling students!</span>
                    </div>
                  )}

                  {studentMsg && (
                    <div className={`p-3 rounded-xl mb-4 text-xs font-semibold flex items-center gap-2 ${
                      studentMsg.includes('success') ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' : 'bg-red-500/10 text-red-400 border border-red-500/20'
                    }`}>
                      {studentMsg.includes('success') ? <CheckCircle2 size={16} /> : <AlertCircle size={16} />}
                      <span>{studentMsg}</span>
                    </div>
                  )}

                  <form onSubmit={handleAddStudent} className="space-y-3.5 text-xs">
                    <div>
                      <label className="block text-slate-400 mb-1">Full Name</label>
                      <input
                        type="text" required placeholder="e.g. Shakib Al Hasan"
                        value={newStudent.name}
                        onChange={(e) => setNewStudent({...newStudent, name: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>

                    <div>
                      <label className="block text-slate-400 mb-1">Email Address (Login ID)</label>
                      <input
                        type="email" required placeholder="shakib@school.com"
                        value={newStudent.email}
                        onChange={(e) => setNewStudent({...newStudent, email: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <div className="flex justify-between items-center mb-1">
                          <label className="text-slate-400">Class</label>
                          <button
                            type="button"
                            onClick={() => setShowClassModal(true)}
                            className="text-indigo-400 hover:underline text-[10px]"
                          >
                            + New Class
                          </button>
                        </div>
                        <select
                          value={newStudent.class_id}
                          onChange={(e) => setNewStudent({...newStudent, class_id: e.target.value})}
                          className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                        >
                          {classes.map(c => (
                            <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
                          ))}
                        </select>
                      </div>
                      <div>
                        <label className="block text-slate-400 mb-1">Roll No</label>
                        <input
                          type="text" required placeholder="103"
                          value={newStudent.roll_number}
                          onChange={(e) => setNewStudent({...newStudent, roll_number: e.target.value})}
                          className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                        />
                      </div>
                    </div>

                    <div className="grid grid-cols-2 gap-3">
                      <div>
                        <label className="block text-slate-400 mb-1">Temporary Password</label>
                        <input
                          type="text" required placeholder="studentpass123"
                          value={newStudent.password}
                          onChange={(e) => setNewStudent({...newStudent, password: e.target.value})}
                          className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white font-mono focus:outline-none focus:border-indigo-500"
                        />
                      </div>
                      <div>
                        <label className="block text-slate-400 mb-1">Blood Group</label>
                        <select
                          value={newStudent.blood_group}
                          onChange={(e) => setNewStudent({...newStudent, blood_group: e.target.value})}
                          className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                        >
                          <option value="A+">A+</option>
                          <option value="A-">A-</option>
                          <option value="B+">B+</option>
                          <option value="B-">B-</option>
                          <option value="O+">O+</option>
                          <option value="O-">O-</option>
                          <option value="AB+">AB+</option>
                          <option value="AB-">AB-</option>
                        </select>
                      </div>
                    </div>

                    <div>
                      <label className="block text-slate-400 mb-1">Guardian Phone (SMS Alert)</label>
                      <input
                        type="text" required placeholder="017xxxxxxxx"
                        value={newStudent.guardian_phone}
                        onChange={(e) => setNewStudent({...newStudent, guardian_phone: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>

                    <button
                      type="submit"
                      disabled={classes.length === 0}
                      className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold rounded-lg transition mt-2 shadow-lg shadow-indigo-600/30 disabled:opacity-50"
                    >
                      Enroll Student
                    </button>
                  </form>
                </div>
              </div>
            )}

            {activeTab === 'teachers' && (
              <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                    <UserCheck size={20} className="text-indigo-400" />
                    <span>Faculty & Teachers ({teachers.length})</span>
                  </h3>
                  <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm">
                      <thead className="bg-slate-950 text-slate-400 uppercase text-xs">
                        <tr>
                          <th className="py-3 px-4 rounded-l-lg">ID</th>
                          <th className="py-3 px-4">Teacher Name</th>
                          <th className="py-3 px-4">Email</th>
                          <th className="py-3 px-4 rounded-r-lg">Role</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-slate-800 text-slate-300">
                        {teachers.length === 0 ? (
                          <tr><td colSpan="4" className="text-center py-6 text-slate-500">No teachers appointed yet. Add one using the form!</td></tr>
                        ) : (
                          teachers.map((t) => (
                            <tr key={t.id} className="hover:bg-slate-800/40 transition">
                              <td className="py-3 px-4 font-mono font-bold text-indigo-400">#{t.id}</td>
                              <td className="py-3 px-4 font-semibold text-white">{t.name}</td>
                              <td className="py-3 px-4 text-slate-400">{t.email}</td>
                              <td className="py-3 px-4"><span className="px-2.5 py-1 bg-indigo-500/20 text-indigo-400 rounded-full text-xs font-mono uppercase">{t.role}</span></td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  </div>
                </div>

                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                    <PlusCircle size={20} className="text-indigo-400" />
                    <span>Create Teacher Account</span>
                  </h3>

                  {teacherMsg && (
                    <div className={`p-3 rounded-xl mb-4 text-xs font-semibold flex items-center gap-2 ${
                      teacherMsg.includes('success') ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' : 'bg-red-500/10 text-red-400 border border-red-500/20'
                    }`}>
                      {teacherMsg.includes('success') ? <CheckCircle2 size={16} /> : <AlertCircle size={16} />}
                      <span>{teacherMsg}</span>
                    </div>
                  )}

                  <form onSubmit={handleAddTeacher} className="space-y-4 text-xs">
                    <div>
                      <label className="block text-slate-400 mb-1">Teacher Full Name</label>
                      <input
                        type="text" required placeholder="e.g. Professor Kamal"
                        value={newTeacher.name}
                        onChange={(e) => setNewTeacher({...newTeacher, name: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>
                    <div>
                      <label className="block text-slate-400 mb-1">Email Address</label>
                      <input
                        type="email" required placeholder="kamal@school.com"
                        value={newTeacher.email}
                        onChange={(e) => setNewTeacher({...newTeacher, email: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>
                    <div>
                      <label className="block text-slate-400 mb-1">Temporary Password</label>
                      <input
                        type="text" required placeholder="teacherpass123"
                        value={newTeacher.password}
                        onChange={(e) => setNewTeacher({...newTeacher, password: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500 font-mono"
                      />
                    </div>
                    <button
                      type="submit"
                      className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold rounded-lg transition mt-2 shadow-lg shadow-indigo-600/30"
                    >
                      Create Teacher Account
                    </button>
                  </form>
                </div>
              </div>
            )}

            {activeTab === 'attendance' && (
              <div className="space-y-8">
                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
                    <div>
                      <h3 className="text-lg font-bold text-white flex items-center gap-2">
                        <CheckSquare size={20} className="text-emerald-400" />
                        <span>Daily Attendance Sheet</span>
                      </h3>
                      <p className="text-xs text-slate-400 mt-1">Select class and date to take roll call.</p>
                    </div>

                    <div className="flex flex-wrap items-center gap-3">
                      <div>
                        <select
                          value={attClassId}
                          onChange={(e) => setAttClassId(e.target.value)}
                          className="bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-xs text-white"
                        >
                          {classes.map(c => (
                            <option key={c.id} value={c.id}>{c.name} - {c.section}</option>
                          ))}
                        </select>
                      </div>

                      <div>
                        <input
                          type="date"
                          value={attDate}
                          onChange={(e) => setAttDate(e.target.value)}
                          className="bg-slate-950 border border-slate-800 rounded-lg px-3 py-2 text-xs text-white"
                        />
                      </div>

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

                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6">
                  <h3 className="text-lg font-bold text-white mb-2 flex items-center gap-2">
                    <Edit3 size={20} className="text-amber-400" />
                    <span>Exam Marks & Grade Entry</span>
                  </h3>
                  <p className="text-xs text-slate-400 mb-6">Input marks to automatically calculate GPA and update the student transcript.</p>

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
                      <label className="block text-slate-400 mb-1">Marks Obtained (out of 100)</label>
                      <div className="flex gap-2">
                        <input
                          type="number" step="0.5" min="0" max="100" required placeholder="85.5"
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
              </div>
            )}

            {activeTab === 'notices' && (
              <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 space-y-4">
                  <h3 className="text-lg font-bold text-white mb-2 flex items-center gap-2">
                    <Bell size={20} className="text-amber-400" />
                    <span>Published Notices</span>
                  </h3>
                  {notices.map((n) => (
                    <div key={n.id} className="p-5 bg-slate-900 border border-slate-800 rounded-2xl">
                      <div className="flex items-center justify-between">
                        <h4 className="font-bold text-white text-base">{n.title}</h4>
                        <span className="text-xs px-2.5 py-1 bg-indigo-600/20 text-indigo-400 rounded-full font-mono uppercase">
                          {n.target_role}
                        </span>
                      </div>
                      <p className="text-slate-300 text-sm mt-2">{n.content}</p>
                      <p className="text-xs text-slate-500 mt-3">Posted on {new Date(n.created_at).toLocaleDateString()}</p>
                    </div>
                  ))}
                </div>

                <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6 h-fit">
                  <h3 className="text-lg font-bold text-white mb-4 flex items-center gap-2">
                    <PlusCircle size={20} className="text-indigo-400" />
                    <span>Publish Announcement</span>
                  </h3>
                  {noticeMsg && (
                    <div className="p-3 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded-xl mb-4 text-xs font-semibold">
                      {noticeMsg}
                    </div>
                  )}
                  <form onSubmit={handleAddNotice} className="space-y-4 text-xs">
                    <div>
                      <label className="block text-slate-400 mb-1">Notice Title</label>
                      <input
                        type="text" required placeholder="e.g. Science Fair 2026"
                        value={newNotice.title}
                        onChange={(e) => setNewNotice({...newNotice, title: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>
                    <div>
                      <label className="block text-slate-400 mb-1">Target Audience</label>
                      <select
                        value={newNotice.target_role}
                        onChange={(e) => setNewNotice({...newNotice, target_role: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      >
                        <option value="all">All (Teachers & Students)</option>
                        <option value="student">Students Only</option>
                        <option value="teacher">Teachers Only</option>
                      </select>
                    </div>
                    <div>
                      <label className="block text-slate-400 mb-1">Description</label>
                      <textarea
                        required rows={4} placeholder="Write announcement details..."
                        value={newNotice.content}
                        onChange={(e) => setNewNotice({...newNotice, content: e.target.value})}
                        className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                      />
                    </div>
                    <button
                      type="submit"
                      className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold rounded-lg transition shadow-lg shadow-indigo-600/30"
                    >
                      Publish Notice
                    </button>
                  </form>
                </div>
              </div>
            )}
          </>
        )}
      </main>

      {showClassModal && (
        <div className="fixed inset-0 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 z-50">
          <div className="bg-slate-900 border border-slate-800 rounded-2xl p-6 max-w-sm w-full shadow-2xl">
            <h3 className="text-lg font-bold text-white mb-2 flex items-center gap-2">
              <BookOpen size={20} className="text-emerald-400" />
              <span>Create New Class</span>
            </h3>
            <p className="text-xs text-slate-400 mb-4">Add a new academic class to assign students.</p>

            {classMsg && (
              <div className="p-3 bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 rounded-xl mb-3 text-xs font-semibold">
                {classMsg}
              </div>
            )}

            <form onSubmit={handleAddClass} className="space-y-3 text-xs">
              <div>
                <label className="block text-slate-400 mb-1">Class Name</label>
                <input
                  type="text" required placeholder="e.g. Class 8"
                  value={newClass.name}
                  onChange={(e) => setNewClass({...newClass, name: e.target.value})}
                  className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-400 mb-1">Section</label>
                  <input
                    type="text" required placeholder="B"
                    value={newClass.section}
                    onChange={(e) => setNewClass({...newClass, section: e.target.value})}
                    className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                  />
                </div>
                <div>
                  <label className="block text-slate-400 mb-1">Room No</label>
                  <input
                    type="text" placeholder="Room 204"
                    value={newClass.room_no}
                    onChange={(e) => setNewClass({...newClass, room_no: e.target.value})}
                    className="w-full bg-slate-950 border border-slate-800 rounded-lg p-2.5 text-white focus:outline-none focus:border-indigo-500"
                  />
                </div>
              </div>
              <div className="flex gap-2 pt-2">
                <button
                  type="button"
                  onClick={() => setShowClassModal(false)}
                  className="w-1/2 py-2.5 bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold rounded-lg transition"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="w-1/2 py-2.5 bg-emerald-600 hover:bg-emerald-500 text-white font-semibold rounded-lg transition shadow-lg shadow-emerald-600/30"
                >
                  Save Class
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
