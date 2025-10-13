import React from 'react'

export default function DrugTable({ data }) {
  return (
    <table border="1" cellPadding="6" style={{ width: '100%', marginTop: 20 }}>
      <thead>
        <tr>
          <th>Drug Name</th>
          <th>Total Quantity</th>
        </tr>
      </thead>
      <tbody>
  {Array.isArray(data) && data.map((d, index) => (
    <tr key={index}>
      <td className="center-cell">{d.drug_name}</td>
      <td className="center-cell">{d.total}</td>
    </tr>
  ))}
</tbody>


    </table>
  )
}
