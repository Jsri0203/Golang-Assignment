 import React, { useEffect, useState } from 'react'
 import { useAuth } from '../context/AuthContext'
 import DrugTable from '../components/DrugTable'
 import DrugChart from '../components/DrugChart'

export default function TopDrugsPage() {
  const { user, logout } = useAuth();
  const [data, setData] = useState([]);
  const [from, setFrom] = useState('2025-01-01');
  const [to, setTo] = useState('2025-12-31');
  const [limit, setLimit] = useState(10);
  const [loading, setLoading] = useState(false);
  const [showForm, setShowForm] = useState(false);

  // Prescription form fields
  const [patientID, setPatientID] = useState('');
  const [physicianID, setPhysicianID] = useState(user.role === 'physician' ? user.userId : '');
  // const [physicianID, setPhysicianID] = useState('');
  const [drugID, setDrugID] = useState('');
  const [quantity, setQuantity] = useState('');
  const [sig, setSig] = useState('');

  // Fetch top drugs
  useEffect(() => {
    const fetchData = async () => {
      setLoading(true);
      try {
        const res = await fetch(
          `http://localhost:8080/analytics/top-drugs?from=${from}&to=${to}&limit=${limit}`,
          {
            headers: {
              'X-Role': user.role,
              'X-User-ID': user.userId
            }
          }
        );
        const result = await res.json();
        setData(Array.isArray(result) ? result : []);
      } catch (err) {
        console.error(err);
      } finally {
        setLoading(false);
      }
    };
    fetchData();
  }, [from, to, limit, user]);

  const handleCancel = () => setShowForm(false);

  const handlePost = async () => {
    // Basic validation
    if (!patientID || !physicianID || !drugID || !quantity || !sig) {
      return alert('Please fill all fields');
    }

    try {
      const res = await fetch('http://localhost:8080/prescriptions', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Role': user.role,
          'X-User-ID': user.userId
        },
        body: JSON.stringify({
          patient_id: parseInt(patientID),
          physician_id: parseInt(physicianID),
          drug_id: parseInt(drugID),
          quantity: parseInt(quantity),
          sig
        })
      });

      if (!res.ok) {
        const errData = await res.json();
        return alert(`Error: ${errData.error}`);
      }

      const result = await res.json();
      alert(`Prescription created with ID: ${result.id}`);
      setShowForm(false);
      // Optionally refresh top drugs data
    } catch (err) {
      console.error(err);
      alert('Internal error');
    }
  };

  return (
    <div style={{ padding: 20 }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 10 }}>
        <h3>Top Drugs Report</h3>
        <div>
          {(user.role === 'physician' || user.role === 'admin') && (
            <button
              onClick={() => setShowForm(true)}
              style={{ marginRight: 10, padding: '6px 12px', borderRadius: 4 }}
            >
              New Prescription
            </button>
          )}
          <button
            onClick={logout}
            style={{ padding: '6px 12px', borderRadius: 4, maxWidth: 250 }}
          >
            Logout
          </button>
        </div>
      </div>

      {/* Filters */}
      <div style={{ marginBottom: 20 }}>
        <label>From: </label>
        <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
        <label> To: </label>
        <input type="date" value={to} onChange={(e) => setTo(e.target.value)} />
        <label> Limit: </label>
        <input type="number" value={limit} onChange={(e) => setLimit(Number(e.target.value))} style={{ width: 60 }} />
      </div>

      {/* Prescription Modal */}
      {showForm && (
  <div
    style={{
      position: 'fixed',
      top: 0,
      left: 0,
      width: '100%',
      height: '100%',
      background: 'rgba(0,0,0,0.5)',
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      zIndex: 1000
    }}
  >
    <div style={{ background: '#fff', padding: 30, borderRadius: 8, width: 450, boxShadow: '0 2px 10px rgba(0,0,0,0.2)' }}>
      <h4 style={{ marginBottom: 20 }}>Create Prescription</h4>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 15 }}>
        <input 
          type="number" 
          placeholder="Patient ID" 
          value={patientID} 
          onChange={e => setPatientID(e.target.value)} 
          style={{ width: '100%', padding: '10px', fontSize: '16px', borderRadius: 4, border: '1px solid #ccc' }} 
        />
        <input 
          type="number" 
          placeholder="Physician ID" 
          value={physicianID} 
          onChange={e => setPhysicianID(e.target.value)} 
          
          style={{ width: '100%', padding: '10px', fontSize: '16px', borderRadius: 4, border: '1px solid #ccc' }} 
        />
        {/* disabled={user.role === 'physician'} */}
        <input 
          type="number" 
          placeholder="Drug ID" 
          value={drugID} 
          onChange={e => setDrugID(e.target.value)} 
          style={{ width: '100%', padding: '10px', fontSize: '16px', borderRadius: 4, border: '1px solid #ccc' }} 
        />
        <input 
          type="number" 
          placeholder="Quantity" 
          value={quantity} 
          onChange={e => setQuantity(e.target.value)} 
          style={{ width: '100%', padding: '10px', fontSize: '16px', borderRadius: 4, border: '1px solid #ccc' }} 
        />
        <input 
          type="text" 
          placeholder="Sig" 
          value={sig} 
          onChange={e => setSig(e.target.value)} 
          style={{ width: '100%', padding: '10px', fontSize: '16px', borderRadius: 4, border: '1px solid #ccc' }} 
        />
      </div>
      <div style={{ marginTop: 20, display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
  <button onClick={handlePost} style={{ padding: '10px 20px', borderRadius: 4, fontSize: '16px' }}>Post</button>
  <button onClick={handleCancel} style={{ padding: '10px 20px', borderRadius: 4, fontSize: '16px' }}>Cancel</button>
</div>

    </div>
  </div>
)}

      {/* Main content */}
      {loading ? (
        <p>Loading...</p>
      ) : data.length === 0 ? (
        <p>No data found for given filters.</p>
      ) : (
        <>
          <DrugTable data={data} />
          <DrugChart data={data} />
        </>
      )}
    </div>
  );
}


