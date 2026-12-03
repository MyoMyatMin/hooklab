import { Head } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';
import type { FormEvent } from 'react';

type Endpoint = { id: number; name: string; token: string; created_at: string };
type Summary = { id: number; method: string; path: string; body_size: number; created_at: string };
type Captured = Summary & { headers: string; query_data: string; body: string; body_encoding: string };
type Tab = 'Body' | 'Headers' | 'Query' | 'Raw';
const base = '/api/hooklab/endpoints';
const sample = { event: 'payment.completed', amount: 1500, currency: 'THB' };

async function api<T>(path: string, init?: RequestInit): Promise<T> {
    const res = await fetch(path, { ...init, cache: 'no-store', headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-HookLab-Client': 'dashboard' } });
    if (!res.ok) {
        const data = await res.json().catch(() => null);
        throw new Error(data?.message || `Request failed (${res.status})`);
    }
    return (res.status === 204 ? undefined : await res.json()) as T;
}
function pretty(value: string) {
    try { return JSON.stringify(JSON.parse(value), null, 2); } catch { return value; }
}
function time(value: string) { return value.replace('T', ' ').replace(/Z$/, ' UTC'); }
function message(error: unknown) { return error instanceof Error ? error.message : 'Unexpected error'; }
function Method({ value }: { value: string }) {
    return <span className={`hl-method hl-${value.toLowerCase()}`}>{value}</span>;
}

export default function HookLab() {
    const [endpoints, setEndpoints] = useState<Endpoint[]>([]);
    const [active, setActive] = useState<number | null>(null);
    const [name, setName] = useState('');
    const [history, setHistory] = useState<Summary[]>([]);
    const [selected, setSelected] = useState<number | null>(null);
    const [detail, setDetail] = useState<Captured | null>(null);
    const [tab, setTab] = useState<Tab>('Body');
    const [search, setSearch] = useState('');
    const [origin, setOrigin] = useState('');
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');
    const [busy, setBusy] = useState(false);
    const [live, setLive] = useState(true);
    const [refreshKey, setRefreshKey] = useState(0);
    const [connected, setConnected] = useState(false);
    const endpoint = endpoints.find((e) => e.id === active);
    const url = endpoint && origin ? `${origin}/api/hook/${endpoint.token}` : '';

    const loadEndpoints = useCallback(async () => {
        const rows = await api<Endpoint[]>(base);
        setEndpoints(rows);
        setActive((old) => rows.some((e) => e.id === old) ? old : rows[0]?.id ?? null);
        setConnected(true);
    }, []);
    useEffect(() => {
        setOrigin(window.location.origin);
        void loadEndpoints().catch((e) => { setError(message(e)); setConnected(false); });
    }, [loadEndpoints]);

    useEffect(() => {
        if (active === null) { setHistory([]); setSelected(null); return; }
        let cancelled = false;
        let running = false;
        async function refresh() {
            if (running) return;
            running = true;
            try {
                const rows = await api<Summary[]>(`${base}/${active}/requests`);
                if (!cancelled) {
                    setHistory(rows);
                    setSelected((old) => rows.some((r) => r.id === old) ? old : rows[0]?.id ?? null);
                    setConnected(true);
                }
            } catch (e) { if (!cancelled) { setError(message(e)); setConnected(false); } }
            finally { running = false; }
        }
        void refresh();
        const timer = live ? window.setInterval(() => { void refresh(); }, 2500) : undefined;
        return () => { cancelled = true; if (timer !== undefined) window.clearInterval(timer); };
    }, [active, live, refreshKey]);

    useEffect(() => {
        setDetail(null);
        if (active === null || selected === null) return;
        let cancelled = false;
        void api<Captured>(`${base}/${active}/requests/${selected}`).then((row) => { if (!cancelled) setDetail(row); }).catch((e) => { if (!cancelled) setError(message(e)); });
        return () => { cancelled = true; };
    }, [active, selected]);

    function choose(id: number) { setActive(id); setHistory([]); setSelected(null); setDetail(null); setError(''); setSearch(''); }
    async function create(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setBusy(true); setError('');
        try {
            const row = await api<Endpoint>(base, { method: 'POST', body: JSON.stringify({ name }) });
            setEndpoints((old) => [row, ...old]); choose(row.id); setName(''); setNotice('Endpoint created.');
        } catch (e) { setError(message(e)); } finally { setBusy(false); }
    }
    async function remove() {
        if (!endpoint || !window.confirm(`Delete ${endpoint.name} and all its captured requests?`)) return;
        setBusy(true); setError('');
        try { await api<void>(`${base}/${endpoint.id}`, { method: 'DELETE' }); choose(0); await loadEndpoints(); setNotice('Endpoint deleted.'); }
        catch (e) { setError(message(e)); } finally { setBusy(false); }
    }
    async function sendSample() {
        if (!url) return;
        setBusy(true); setError('');
        try {
            const res = await fetch(url + '?source=hooklab-demo', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(sample) });
            if (!res.ok) throw new Error(`Capture failed (${res.status})`);
            setLive(true); setRefreshKey((n) => n + 1); setNotice('Test request sent. It will appear in the feed.');
        } catch (e) { setError(message(e)); } finally { setBusy(false); }
    }
    async function copy(value: string) {
        try { await navigator.clipboard.writeText(value); setNotice('Copied to clipboard.'); }
        catch { setError('Clipboard unavailable. Select and copy the text manually.'); }
    }
    const filtered = history.filter((r) => `${r.method} ${r.path} ${r.id}`.toLowerCase().includes(search.toLowerCase()));
    const shown = detail && detail.id === selected && active !== null ? detail : null;
    const content = shown ? tab === 'Headers' ? pretty(shown.headers) : tab === 'Query' ? pretty(shown.query_data) : tab === 'Raw' ? shown.body : shown.body_encoding === 'base64' ? shown.body : pretty(shown.body) : '';

    return <>
        <Head title="HookLab — Webhook Inspector" />
        <div className="hl-shell">
            <aside className="hl-sidebar">
                <div className="hl-brand"><span className="hl-logo">⌁</span><div><strong>HookLab</strong><small>WEBHOOK WORKBENCH</small></div></div>
                <div className="hl-section-label">WORKSPACE <span>LOCAL</span></div>
                <form onSubmit={create} className="hl-create">
                    <label htmlFor="endpoint-name">New endpoint</label>
                    <input id="endpoint-name" value={name} onChange={(e) => setName(e.target.value)} maxLength={80} placeholder="e.g. GitHub events" required />
                    <button className="hl-primary" disabled={busy || !name.trim()}>+ Create endpoint</button>
                </form>
                <div className="hl-section-label">ENDPOINTS <span>{endpoints.length}</span></div>
                <nav className="hl-endpoints" aria-label="Endpoints">
                    {endpoints.map((e) => <button key={e.id} className={e.id === active ? 'active' : ''} onClick={() => { if (e.id !== active) choose(e.id); }}><span className="hl-dot"/><span>{e.name}<small>{e.token.slice(0, 8)}…</small></span><span>›</span></button>)}
                    {!endpoints.length && <p className="hl-muted">No endpoints yet.</p>}
                </nav>
                <footer><span className="hl-dot"/> Local development only <small>v0.1.0 · Laravel Go</small></footer>
            </aside>
            <main className="hl-main">
                <header className="hl-top"><div><div className="hl-eyebrow">DEVELOPER TOOLS / REQUEST INSPECTOR</div><h1>{endpoint?.name || 'Webhook inspector'}</h1><p>Capture, inspect and debug incoming HTTP requests.</p></div><div className="hl-live"><span className={`hl-dot ${connected ? '' : 'offline'}`}/>{connected ? 'Connected' : 'Connecting / offline'}</div></header>
                {error && <div className="hl-alert" role="alert">{error}<button onClick={() => setError('')} aria-label="Dismiss error">×</button></div>}
                {notice && <div className="hl-notice" role="status">{notice}<button onClick={() => setNotice('')} aria-label="Dismiss message">×</button></div>}
                {!endpoint ? <section className="hl-empty hl-welcome"><span className="hl-empty-icon">⌁</span><h2>Your first webhook starts here</h2><p>Create an endpoint using the sidebar. HookLab will give you a unique URL that captures requests and stores them in PostgreSQL.</p><div className="hl-steps"><span>01 Create</span><span>02 Send</span><span>03 Inspect</span></div></section> : <>
                    <section className="hl-endpoint-card"><div className="hl-section-label">LISTENING URL <span>ANY HTTP METHOD</span></div><div className="hl-url"><code>{url}</code><button onClick={() => void copy(url)} disabled={!url}>Copy URL</button></div><div className="hl-actions"><button className="hl-primary" disabled={busy || !url} onClick={() => void sendSample()}>▶ Send test request</button><button onClick={() => void copy(`curl -X POST '${url}' -H 'Content-Type: application/json' -d '${JSON.stringify(sample)}'`)} disabled={!url}>Copy cURL</button><button className="hl-danger" disabled={busy} onClick={() => void remove()}>Delete endpoint</button></div></section>
                    <div className="hl-metrics"><div><small>RECENT REQUESTS</small><strong>{history.length}<span> / 50</span></strong></div><div><small>LATEST METHOD</small><strong>{history[0]?.method || '—'}</strong></div><div><small>LAST PAYLOAD</small><strong>{history[0] ? `${history[0].body_size} B` : '—'}</strong></div></div>
                    <section className="hl-inspector"><div className="hl-feed"><div className="hl-panel-head"><h2>Request feed</h2><button onClick={() => setLive(!live)}>{live ? 'Ⅱ Pause' : '▶ Resume'}</button></div><div className="hl-feed-search"><input aria-label="Filter requests" placeholder="Filter method, path or ID…" value={search} onChange={(e) => setSearch(e.target.value)}/><small>{live ? 'Auto-refresh · 2.5s' : 'Paused'}</small></div><div className="hl-requests">{filtered.map((r) => <button key={r.id} className={`hl-request ${selected === r.id ? 'active' : ''}`} onClick={() => setSelected(r.id)}><div><Method value={r.method}/><small>#{r.id}</small></div><code>{r.path}</code><small>{time(r.created_at)} · {r.body_size} B</small></button>)}{!filtered.length && <div className="hl-empty"><p>{history.length ? 'No matching requests.' : 'Waiting for requests…'}</p><small>{history.length ? 'Try a different filter.' : 'Send a test request to get started.'}</small></div>}</div></div>
                    <div className="hl-detail"><div className="hl-panel-head"><h2>Request details</h2>{shown && <small>#{shown.id}</small>}</div>{shown ? <><div className="hl-request-meta"><Method value={shown.method}/><code>{shown.path}</code><small>{shown.body_size} bytes</small></div><div className="hl-tabs" role="group" aria-label="Request details">{(['Body','Headers','Query','Raw'] as Tab[]).map((t) => <button key={t} aria-pressed={tab === t} className={tab === t ? 'active' : ''} onClick={() => setTab(t)}>{t}</button>)}</div><div className="hl-code-header"><small>{tab === 'Body' || tab === 'Raw' ? shown.body_encoding.toUpperCase() : 'JSON'}</small><button onClick={() => void copy(content)}>Copy</button></div><pre className="hl-code">{content || '(empty)'}</pre><p className="hl-footnote">Sensitive header and query names are redacted. Body contents are stored as received; use test data only.</p></> : <div className="hl-empty"><span className="hl-empty-icon">⌗</span><p>{selected ? 'Loading request…' : 'Select a request to inspect'}</p></div>}</div></section>
                </>}
            </main>
        </div>
    </>;
}
