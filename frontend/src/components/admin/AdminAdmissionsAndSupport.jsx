import { useEffect, useState } from 'react';
import API from '../../api';
import { AlertBox, Badge } from '../CommonUI';

// AdminAdmissionsAndSupport: অনলাইন ভর্তির আবেদন অনুমোদন এবং হেল্পলাইন টিকিটের উত্তর দেওয়ার কম্পোনেন্ট
export default function AdminAdmissionsAndSupport({ onChanged }) {
  const [admissions, setAdmissions] = useState([]);
  const [tickets, setTickets] = useState([]);
  const [replyMap, setReplyMap] = useState({});
  const [msg, setMsg] = useState({ type: 'success', text: '' });

  const reload = async () => {
    const [aRes, tRes] = await Promise.all([API.get('/admin/admissions'), API.get('/admin/support/tickets')]);
    setAdmissions(aRes.data.admissions || []);
    setTickets(tRes.data.tickets || []);
  };

  useEffect(() => {
    let active = true;
    Promise.all([API.get('/admin/admissions'), API.get('/admin/support/tickets')]).then(([aRes, tRes]) => {
      if (!active) return;
      setAdmissions(aRes.data.admissions || []);
      setTickets(tRes.data.tickets || []);
    });
    return () => {
      active = false;
    };
  }, []);

  const reviewAdmission = async (id, action) => {
    try {
      const res = await API.patch(`/admin/admissions/${id}`, { action, roll_number: `ADM-${id}` });
      setMsg({ type: 'success', text: res.data.message });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Action failed' });
    }
  };

  const resolveTicket = async (t, status) => {
    try {
      await API.patch(`/admin/support/tickets/${t.id}`, {
        status,
        admin_reply: replyMap[t.id] ?? t.admin_reply ?? '',
      });
      setMsg({ type: 'success', text: 'Ticket updated!' });
      reload();
      if (onChanged) onChanged();
    } catch (err) {
      setMsg({ type: 'error', text: err.response?.data?.error || 'Failed to update ticket' });
    }
  };

  return (
    <div className="space-y-6">
      <AlertBox type={msg.type} message={msg.text} onClose={() => setMsg({ type: 'success', text: '' })} />

      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-3">
        <h3 className="font-bold text-base text-slate-900 dark:text-white">Admission Requests ({admissions.length})</h3>
        {admissions.length === 0 ? (
          <p className="text-xs text-slate-500">No admission applications yet.</p>
        ) : (
          <div className="space-y-2 text-xs">
            {admissions.map((a) => (
              <div key={a.id} className="p-3 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg flex flex-wrap items-center justify-between gap-2">
                <div>
                  <p className="font-bold text-slate-900 dark:text-white">{a.student_name} ({a.email})</p>
                  <p className="text-slate-500">
                    Class: {a.desired_class?.name} • Guardian: {a.guardian_phone}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <Badge status={a.status} />
                  {a.status === 'pending' && (
                    <>
                      <button
                        type="button"
                        onClick={() => reviewAdmission(a.id, 'approve')}
                        className="px-2.5 py-1 bg-emerald-600 text-white rounded font-semibold"
                      >
                        Approve
                      </button>
                      <button
                        type="button"
                        onClick={() => reviewAdmission(a.id, 'reject')}
                        className="px-2.5 py-1 bg-red-600 text-white rounded font-semibold"
                      >
                        Reject
                      </button>
                    </>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl p-5 space-y-3">
        <h3 className="font-bold text-base text-slate-900 dark:text-white">Helpline & Support Tickets ({tickets.length})</h3>
        {tickets.length === 0 ? (
          <p className="text-xs text-slate-500">No helpline tickets yet.</p>
        ) : (
          <div className="space-y-3 text-xs">
            {tickets.map((t) => (
              <div key={t.id} className="p-4 bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-800 rounded-lg space-y-2">
                <div className="flex items-center justify-between gap-2">
                  <span className="font-bold text-slate-900 dark:text-white">{t.subject}</span>
                  <Badge status={t.status} />
                </div>
                <p className="text-slate-600 dark:text-slate-300">{t.message}</p>
                <p className="text-[11px] text-slate-500">From: {t.sender_name} ({t.sender_email})</p>
                <div className="flex flex-wrap gap-2 pt-1">
                  <input
                    type="text"
                    placeholder="Write admin reply..."
                    value={replyMap[t.id] ?? t.admin_reply ?? ''}
                    onChange={(e) => setReplyMap({ ...replyMap, [t.id]: e.target.value })}
                    className="flex-1 min-w-[200px] bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-lg px-3 py-1.5"
                  />
                  <button
                    type="button"
                    onClick={() => resolveTicket(t, 'in_progress')}
                    className="px-3 py-1.5 bg-sky-600 text-white rounded-lg font-semibold"
                  >
                    In Progress
                  </button>
                  <button
                    type="button"
                    onClick={() => resolveTicket(t, 'resolved')}
                    className="px-3 py-1.5 bg-emerald-600 text-white rounded-lg font-semibold"
                  >
                    Mark Resolved
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
