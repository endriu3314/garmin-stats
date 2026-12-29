import { useEffect, useState } from 'react';
import { card, muted } from './charts';

interface Field {
    num: number;
    value: unknown;
}

interface MessagePage {
    header: { protocolVersion: number; profileVersion: number; dataSize: number };
    summary: { num: number; name: string; count: number }[];
    total: number;
    offset: number;
    limit: number;
    messages: {
        index: number;
        num: number;
        name: string;
        fields: (Field & { type: string })[];
        developerFields: (Field & { developerDataIndex: number; name: string; units: string })[];
    }[];
}

const control =
    'rounded-md border border-[#e3e3e0] bg-white px-3 py-1 text-sm dark:border-[#3E3E3A] dark:bg-[#161615] disabled:opacity-50';
const fieldRow =
    'grid grid-cols-[minmax(0,1fr)_minmax(0,2fr)] gap-3 border-t border-[#e3e3e0] py-2 dark:border-[#3E3E3A]';

function Messages({ activityId }: { activityId: string }) {
    const [type, setType] = useState('');
    const [offset, setOffset] = useState(0);
    const [attempt, setAttempt] = useState(0);
    const [result, setResult] = useState<{ key: string; page: MessagePage | null }>();
    const [summary, setSummary] = useState<MessagePage['summary']>([]);
    const query = new URLSearchParams({ type, offset: String(offset) }).toString();
    const key = `${query}:${attempt}`;

    useEffect(() => {
        const controller = new AbortController();
        fetch(`/activities/${encodeURIComponent(activityId)}/messages?${query}`, {
            headers: { Accept: 'application/json' },
            signal: controller.signal,
        })
            .then(async (response) => {
                if (!response.ok) throw new Error('Unable to load FIT messages');
                const page: MessagePage = await response.json();
                if (!controller.signal.aborted) {
                    setSummary(page.summary);
                    setResult({ key, page });
                }
            })
            .catch(() => {
                if (!controller.signal.aborted) setResult({ key, page: null });
            });
        return () => controller.abort();
    }, [activityId, key, query]);

    const current = result?.key === key ? result : undefined;
    const page = current?.page;
    return (
        <div className="mt-3 space-y-3">
            <label className="flex flex-wrap items-center gap-2 text-sm">
                Message type
                <select
                    className={control}
                    value={type}
                    onChange={(e) => {
                        setType(e.target.value);
                        setOffset(0);
                    }}
                >
                    <option value="">All message types</option>
                    {summary.map((item) => (
                        <option key={item.num} value={item.name}>
                            {item.name} ({item.count})
                        </option>
                    ))}
                </select>
            </label>
            {!current && (
                <p role="status" className={muted}>
                    Loading FIT messages…
                </p>
            )}
            {current && !page && (
                <div className="flex items-center gap-3">
                    <p role="alert">Could not load FIT messages.</p>
                    <button type="button" className={control} onClick={() => setAttempt(attempt + 1)}>
                        Retry
                    </button>
                </div>
            )}
            {page && (
                <>
                    <p className={`text-xs ${muted}`}>
                        Protocol {page.header.protocolVersion >> 4}.{page.header.protocolVersion & 15} · Profile{' '}
                        {(page.header.profileVersion / 100).toFixed(2)} · {page.header.dataSize.toLocaleString()} bytes
                        of data
                    </p>
                    {page.messages.length === 0 ? (
                        <p className={muted}>No matching messages.</p>
                    ) : (
                        <div className="divide-y divide-[#e3e3e0] dark:divide-[#3E3E3A]">
                            {page.messages.map((message) => (
                                <details key={message.index} className="py-2">
                                    <summary className="cursor-pointer font-mono text-sm">
                                        #{message.index} {message.name} ({message.num})
                                    </summary>
                                    <dl className="mt-2 text-sm">
                                        {message.fields.map((field) => (
                                            <div key={field.num} className={fieldRow}>
                                                <dt>
                                                    Field {field.num} ({field.type})
                                                </dt>
                                                <dd className="font-mono break-all">{JSON.stringify(field.value)}</dd>
                                            </div>
                                        ))}
                                        {message.developerFields.map((field) => (
                                            <div key={`${field.developerDataIndex}:${field.num}`} className={fieldRow}>
                                                <dt>
                                                    {field.name || 'Developer field'} ({field.developerDataIndex}:
                                                    {field.num}){field.units && ` · ${field.units}`}
                                                </dt>
                                                <dd className="font-mono break-all">{JSON.stringify(field.value)}</dd>
                                            </div>
                                        ))}
                                    </dl>
                                    {message.fields.length === 0 && message.developerFields.length === 0 && (
                                        <p className={`mt-2 text-sm ${muted}`}>No decoded fields.</p>
                                    )}
                                </details>
                            ))}
                        </div>
                    )}
                    {page.total > page.limit && (
                        <div className="flex flex-wrap items-center gap-3 text-sm">
                            <button
                                type="button"
                                className={control}
                                disabled={page.offset === 0}
                                onClick={() => setOffset(Math.max(0, page.offset - page.limit))}
                            >
                                Previous
                            </button>
                            <span>
                                {page.offset + 1}–{page.offset + page.messages.length} of {page.total}
                            </span>
                            <button
                                type="button"
                                className={control}
                                disabled={page.offset + page.limit >= page.total}
                                onClick={() => setOffset(page.offset + page.limit)}
                            >
                                Next
                            </button>
                        </div>
                    )}
                </>
            )}
        </div>
    );
}

export default function FitMessageInspector({ activityId }: { activityId: string }) {
    const [open, setOpen] = useState(false);
    return (
        <details className={`${card} mt-6`} onToggle={(e) => setOpen(e.currentTarget.open)}>
            <summary className="cursor-pointer text-lg font-medium">FIT Message Inspector</summary>
            {open && <Messages key={activityId} activityId={activityId} />}
        </details>
    );
}
