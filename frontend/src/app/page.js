"use client";

import { useEffect, useState } from "react";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8000/api";

const initialForm = {
  nomor_rekening: "",
  nama_nasabah: "",
  jenis_akad: "Wadiah",
  kode_cabang: "CBG-BGR",
  saldo: 0,
  status: "AKTIF",
};

export default function HomePage() {
  const [rekeningList, setRekeningList] = useState([]);
  const [selectedDetail, setSelectedDetail] = useState(null);
  const [editingId, setEditingId] = useState(null);
  const [form, setForm] = useState(initialForm);
  const [errorMsg, setErrorMsg] = useState("");
  const [successMsg, setSuccessMsg] = useState("");
  const [lastMeta, setLastMeta] = useState({ instance: "-", requestId: "-" });
  const [loading, setLoading] = useState(false);

  const formatRupiah = (angka) =>
    new Intl.NumberFormat("id-ID", {
      style: "currency",
      currency: "IDR",
      maximumFractionDigits: 0,
    }).format(angka || 0);

  const fetchList = async () => {
    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/rekening`, { cache: "no-store" });
      const json = await res.json();
      if (!res.ok) throw new Error(json.error || "Gagal memuat data");
      setRekeningList(json.data || []);
      setLastMeta({
        instance: json.instance || res.headers.get("X-Served-By") || "-",
        requestId: json.request_id || res.headers.get("X-Request-ID") || "-",
      });
    } catch (err) {
      setErrorMsg(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchList();
  }, []);

  const handleViewDetail = async (id) => {
    setErrorMsg("");
    try {
      const res = await fetch(`${API_BASE}/rekening/${id}`, { cache: "no-store" });
      const json = await res.json();
      if (!res.ok) throw new Error(json.error || "Gagal mengambil detail");
      setSelectedDetail(json.data);
      setLastMeta({
        instance: json.instance || "-",
        requestId: json.request_id || "-",
      });
    } catch (err) {
      setErrorMsg(err.message);
    }
  };

  const handleEditClick = (item) => {
    setErrorMsg("");
    setSuccessMsg("");
    setEditingId(item.id);
    setForm({
      nomor_rekening: item.nomor_rekening,
      nama_nasabah: item.nama_nasabah,
      jenis_akad: item.jenis_akad,
      kode_cabang: item.kode_cabang,
      saldo: item.saldo,
      status: item.status,
    });
  };

  const handleCancelEdit = () => {
    setEditingId(null);
    setForm(initialForm);
    setErrorMsg("");
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setErrorMsg("");
    setSuccessMsg("");

    const payload = {
      ...form,
      saldo: Number(form.saldo),
    };

    try {
      const url = editingId
        ? `${API_BASE}/rekening/${editingId}`
        : `${API_BASE}/rekening`;
      const method = editingId ? "PUT" : "POST";

      const res = await fetch(url, {
        method,
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const json = await res.json();

      setLastMeta({
        instance: json.instance || res.headers.get("X-Served-By") || "-",
        requestId: json.request_id || res.headers.get("X-Request-ID") || "-",
      });

      if (!res.ok) {
        throw new Error(json.error || "Validasi gagal");
      }

      setSuccessMsg(
        editingId
          ? `Rekening ${json.data.nomor_rekening} berhasil diperbarui.`
          : `Rekening baru ${json.data.nomor_rekening} berhasil ditambahkan.`
      );
      setEditingId(null);
      setForm(initialForm);
      if (selectedDetail && editingId === selectedDetail.id) {
        setSelectedDetail(json.data);
      }
      fetchList();
    } catch (err) {
      setErrorMsg(err.message);
    }
  };

  const handleDelete = async (item) => {
    if (!window.confirm(`Hapus rekening ${item.nomor_rekening} (${item.nama_nasabah})?`)) {
      return;
    }
    setErrorMsg("");
    setSuccessMsg("");

    try {
      const res = await fetch(`${API_BASE}/rekening/${item.id}`, {
        method: "DELETE",
      });
      const json = await res.json();
      setLastMeta({
        instance: json.instance || "-",
        requestId: json.request_id || "-",
      });

      if (!res.ok) throw new Error(json.error || "Gagal menghapus rekening");

      setSuccessMsg(`Rekening ${item.nomor_rekening} berhasil dihapus.`);
      if (selectedDetail && selectedDetail.id === item.id) {
        setSelectedDetail(null);
      }
      fetchList();
    } catch (err) {
      setErrorMsg(err.message);
    }
  };

  return (
    <div className="container">
      <div className="header">
        <div>
          <h1>Bank Syariah — Layanan Rekening Nasabah</h1>
          <p>Pre-UTS Sistem Terdistribusi (3-Tier: Next.js + Go REST + PostgreSQL)</p>
        </div>
        <div className="meta-badge">
          <div>Backend Node: <strong>{lastMeta.instance}</strong></div>
          <div>Request ID: <strong>{lastMeta.requestId}</strong></div>
        </div>
      </div>

      {errorMsg && <div className="alert alert-error">Error: {errorMsg}</div>}
      {successMsg && <div className="alert alert-success">{successMsg}</div>}

      <div className="grid">
        <div className="card">
          <h2>{editingId ? `Edit Rekening #${editingId}` : "Buka Rekening Baru"}</h2>
          <form onSubmit={handleSubmit}>
            <div className="form-group">
              <label>Nomor Rekening (8–20 digit)</label>
              <input
                type="text"
                value={form.nomor_rekening}
                disabled={Boolean(editingId)}
                onChange={(e) => setForm({ ...form, nomor_rekening: e.target.value })}
                placeholder="Contoh: 7001001004"
                required
              />
            </div>

            <div className="form-group">
              <label>Nama Nasabah</label>
              <input
                type="text"
                value={form.nama_nasabah}
                onChange={(e) => setForm({ ...form, nama_nasabah: e.target.value })}
                placeholder="Minimal 3 karakter"
                required
              />
            </div>

            <div className="form-group">
              <label>Jenis Akad</label>
              <select
                value={form.jenis_akad}
                onChange={(e) => setForm({ ...form, jenis_akad: e.target.value })}
              >
                <option value="Wadiah">Wadiah</option>
                <option value="Mudharabah">Mudharabah</option>
                <option value="Murabahah">Murabahah</option>
                <option value="Musyarakah">Musyarakah</option>
              </select>
            </div>

            <div className="form-group">
              <label>Kode Cabang</label>
              <input
                type="text"
                value={form.kode_cabang}
                onChange={(e) => setForm({ ...form, kode_cabang: e.target.value })}
                placeholder="Contoh: CBG-BGR"
                required
              />
            </div>

            <div className="form-group">
              <label>Saldo (Rp)</label>
              <input
                type="number"
                value={form.saldo}
                onChange={(e) => setForm({ ...form, saldo: e.target.value })}
                required
              />
            </div>

            <div className="form-group">
              <label>Status Rekening</label>
              <select
                value={form.status}
                onChange={(e) => setForm({ ...form, status: e.target.value })}
              >
                <option value="AKTIF">AKTIF</option>
                <option value="NONAKTIF">NONAKTIF</option>
              </select>
            </div>

            <div style={{ display: "flex", gap: "8px", marginTop: "14px" }}>
              <button type="submit" className="btn btn-primary">
                {editingId ? "Simpan Perubahan" : "Tambah Rekening"}
              </button>
              {editingId && (
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={handleCancelEdit}
                >
                  Batal
                </button>
              )}
            </div>
          </form>
        </div>

        <div>
          {selectedDetail && (
            <div className="card">
              <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "10px" }}>
                <h2 style={{ marginBottom: 0, borderBottom: "none", paddingBottom: 0 }}>
                  Detail Rekening #{selectedDetail.id}
                </h2>
                <button
                  className="btn btn-secondary btn-sm"
                  onClick={() => setSelectedDetail(null)}
                >
                  Tutup Detail
                </button>
              </div>
              <div className="detail-grid">
                <div><strong>Nomor Rekening:</strong> {selectedDetail.nomor_rekening}</div>
                <div><strong>Nama Nasabah:</strong> {selectedDetail.nama_nasabah}</div>
                <div><strong>Jenis Akad:</strong> {selectedDetail.jenis_akad}</div>
                <div><strong>Kode Cabang:</strong> {selectedDetail.kode_cabang}</div>
                <div><strong>Saldo:</strong> {formatRupiah(selectedDetail.saldo)}</div>
                <div><strong>Status:</strong> {selectedDetail.status}</div>
                <div><strong>Dibuat:</strong> {new Date(selectedDetail.created_at).toLocaleString("id-ID")}</div>
                <div><strong>Diperbarui:</strong> {new Date(selectedDetail.updated_at).toLocaleString("id-ID")}</div>
              </div>
            </div>
          )}

          <div className="card">
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "12px" }}>
              <h2 style={{ marginBottom: 0, borderBottom: "none", paddingBottom: 0 }}>
                Daftar Rekening Syariah ({rekeningList.length})
              </h2>
              <button className="btn btn-secondary btn-sm" onClick={fetchList}>
                Refresh
              </button>
            </div>

            {loading ? (
              <p>Memuat data rekening...</p>
            ) : (
              <div style={{ overflowX: "auto" }}>
                <table>
                  <thead>
                    <tr>
                      <th>No. Rekening</th>
                      <th>Nasabah</th>
                      <th>Akad</th>
                      <th>Cabang</th>
                      <th>Saldo</th>
                      <th>Status</th>
                      <th>Aksi</th>
                    </tr>
                  </thead>
                  <tbody>
                    {rekeningList.map((item) => (
                      <tr key={item.id}>
                        <td><strong>{item.nomor_rekening}</strong></td>
                        <td>{item.nama_nasabah}</td>
                        <td>{item.jenis_akad}</td>
                        <td>{item.kode_cabang}</td>
                        <td>{formatRupiah(item.saldo)}</td>
                        <td>
                          <span
                            className={`badge ${
                              item.status === "AKTIF" ? "badge-aktif" : "badge-nonaktif"
                            }`}
                          >
                            {item.status}
                          </span>
                        </td>
                        <td style={{ whiteSpace: "nowrap" }}>
                          <button
                            className="btn btn-info btn-sm"
                            onClick={() => handleViewDetail(item.id)}
                          >
                            Detail
                          </button>
                          <button
                            className="btn btn-warning btn-sm"
                            onClick={() => handleEditClick(item)}
                          >
                            Edit
                          </button>
                          <button
                            className="btn btn-danger btn-sm"
                            onClick={() => handleDelete(item)}
                          >
                            Hapus
                          </button>
                        </td>
                      </tr>
                    ))}
                    {rekeningList.length === 0 && (
                      <tr>
                        <td colSpan="7" style={{ textAlign: "center", color: "#64748b" }}>
                          Belum ada data rekening.
                        </td>
                      </tr>
                    )}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
