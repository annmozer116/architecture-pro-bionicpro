import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';

const API_BASE = process.env.REACT_APP_REPORT_URL || 'http://localhost:3000/api';

// MartRow matches report-service MartRow
interface MartRow {
    event_date: string;
    customer_id: number;
    customer_name: string;
    customer_email: string;
    prosthesis_id: number;
    prosthesis_model: string;
    installation_date: string;
    last_calibration_date: string;
    total_events: number;
    avg_response_time_ms: number;
    avg_signal_quality: number;
    avg_battery_level: number;
    success_rate: number;
    grab_count: number;
    release_count: number;
    point_count: number;
    slow_responses_count: number;
    failed_actions_count: number;
    low_battery_events: number;
}

interface ReportResponse {
    user_id: string;
    username: string;
    email: string;
    start_date: string;
    end_date: string;
    data: MartRow[];
    count: number;
}

// GET /api/reports/file returns { ready: true, url: "<CDN_URL>" }
interface ReportFileResponse {
    ready: boolean;
    url: string;
}

// Helper to format date as YYYY-MM-DD
function formatDate(d: Date): string {
    return d.toISOString().slice(0, 10);
}

const ReportPage: React.FC = () => {
    const { user, loading, error, checkAuth, logout } = useAuth();

    // Default dates: last 30 days
    const today = new Date();
    const thirtyDaysAgo = new Date(today);
    thirtyDaysAgo.setDate(today.getDate() - 30);

    const [startDate, setStartDate] = useState(formatDate(thirtyDaysAgo));
    const [endDate, setEndDate] = useState(formatDate(today));
    const [reportLoading, setReportLoading] = useState(false);
    const [reportError, setReportError] = useState<string | null>(null);
    const [reportData, setReportData] = useState<ReportResponse | null>(null);
    const [fileDownloadLoading, setFileDownloadLoading] = useState(false);
    const [fileDownloadError, setFileDownloadError] = useState<string | null>(null);

    const fetchReport = async () => {
        const apiUrl = API_BASE;
        if (!apiUrl) {
            setReportError('API_BASE is not set');
            return;
        }
        if (!startDate || !endDate) {
            setReportError('Please select start and end dates');
            return;
        }

        try {
            setReportLoading(true);
            setReportError(null);
            setReportData(null);

            const url = `${apiUrl}/reports?start_date=${encodeURIComponent(startDate)}&end_date=${encodeURIComponent(endDate)}`;
            const response = await fetch(url, {
                credentials: 'include',
            });

            if (!response.ok) {
                const text = await response.text();
                throw new Error(response.status === 401 ? 'Not authenticated' : text || `Request failed: ${response.status}`);
            }

            const data: ReportResponse = await response.json();
            setReportData(data);
        } catch (err) {
            setReportError(err instanceof Error ? err.message : 'An error occurred');
        } finally {
            setReportLoading(false);
        }
    };

    // Get report file URL from API (generates and stores in S3 if needed), then open CDN URL for download
    const downloadReportFile = async () => {
        if (!API_BASE || !startDate || !endDate) {
            setFileDownloadError(API_BASE ? 'Please select start and end dates' : 'API base URL is not set');
            return;
        }
        try {
            setFileDownloadLoading(true);
            setFileDownloadError(null);
            const url = `${API_BASE}/reports/file?start_date=${encodeURIComponent(startDate)}&end_date=${encodeURIComponent(endDate)}`;
            const response = await fetch(url, { credentials: 'include' });
            if (!response.ok) {
                const text = await response.text();
                throw new Error(response.status === 401 ? 'Not authenticated' : text || `Request failed: ${response.status}`);
            }
            const data: ReportFileResponse = await response.json();
            if (!data.url) throw new Error('No download URL returned');
            window.open(data.url, '_blank', 'noopener,noreferrer');
        } catch (err) {
            setFileDownloadError(err instanceof Error ? err.message : 'Failed to get report file');
        } finally {
            setFileDownloadLoading(false);
        }
    };

    if (loading) {
        return (
            <div className="flex items-center justify-center min-h-screen bg-gray-100">
                <div className="text-gray-600">Checking authentication...</div>
            </div>
        );
    }

    if (error) {
        return (
            <div className="flex flex-col items-center justify-center min-h-screen bg-gray-100">
                <div className="p-8 bg-white rounded-lg shadow-md max-w-md">
                    <p className="text-red-600 mb-4">{error}</p>
                    <button
                        onClick={() => checkAuth()}
                        className="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600"
                    >
                        Retry
                    </button>
                </div>
            </div>
        );
    }

    if (!user) {
        return (
            <div className="flex flex-col items-center justify-center min-h-screen bg-gray-100">
                <div className="p-8 bg-white rounded-lg shadow-md">
                    <p className="text-gray-600 mb-4">Redirecting to login...</p>
                    <p className="text-sm text-gray-500">If you are not redirected, enable cookies and try again.</p>
                </div>
            </div>
        );
    }

    return (
        <div className="flex flex-col items-center min-h-screen bg-gray-100 py-8">
            <div className="w-full max-w-5xl space-y-6 px-4">
                {/* Header */}
                <div className="p-6 bg-white rounded-lg shadow-md">
                    <h1 className="text-2xl font-bold mb-2">Prosthesis Telemetry Reports</h1>
                    <p className="text-gray-600 text-sm">
                        Logged in as <span className="font-medium">{user.username}</span>
                        {user.email && <span className="text-gray-500"> ({user.email})</span>}
                    </p>
                </div>

                {/* Date selection */}
                <div className="p-6 bg-white rounded-lg shadow-md">
                    <h2 className="text-lg font-semibold mb-4">Select Date Range</h2>
                    <div className="flex flex-wrap gap-4 items-end">
                        <div>
                            <label className="block text-sm text-gray-600 mb-1">Start Date</label>
                            <input
                                type="date"
                                value={startDate}
                                onChange={(e) => setStartDate(e.target.value)}
                                className="px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
                            />
                        </div>
                        <div>
                            <label className="block text-sm text-gray-600 mb-1">End Date</label>
                            <input
                                type="date"
                                value={endDate}
                                onChange={(e) => setEndDate(e.target.value)}
                                className="px-3 py-2 border border-gray-300 rounded focus:outline-none focus:ring-2 focus:ring-blue-500"
                            />
                        </div>
                        <button
                            onClick={fetchReport}
                            disabled={reportLoading}
                            className={`px-5 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 ${reportLoading ? 'opacity-50 cursor-not-allowed' : ''}`}
                        >
                            {reportLoading ? 'Loading...' : 'Get Report'}
                        </button>
                        <button
                            onClick={downloadReportFile}
                            disabled={fileDownloadLoading || !startDate || !endDate}
                            className={`px-5 py-2 bg-emerald-600 text-white rounded hover:bg-emerald-700 ${fileDownloadLoading ? 'opacity-50 cursor-not-allowed' : ''}`}
                            title="Generate or fetch report from CDN and open for download"
                        >
                            {fileDownloadLoading ? 'Preparing...' : 'Download report file (CDN)'}
                        </button>
                    </div>

                    {reportError && (
                        <div className="mt-4 p-3 bg-red-100 text-red-700 rounded text-sm">
                            {reportError}
                        </div>
                    )}
                    {fileDownloadError && (
                        <div className="mt-4 p-3 bg-amber-100 text-amber-800 rounded text-sm">
                            {fileDownloadError}
                        </div>
                    )}
                </div>

                {/* Results */}
                {reportData && (
                    <div className="p-6 bg-white rounded-lg shadow-md">
                        <h2 className="text-lg font-semibold mb-2">
                            Results ({reportData.count} rows)
                        </h2>
                        <p className="text-sm text-gray-500 mb-4">
                            Data for <span className="font-medium">{reportData.email}</span> from {reportData.start_date} to {reportData.end_date}
                        </p>

                        {reportData.data.length === 0 ? (
                            <p className="text-gray-500">No data found for the selected period.</p>
                        ) : (
                            <div className="overflow-x-auto">
                                <table className="min-w-full text-sm border border-gray-200">
                                    <thead className="bg-gray-50">
                                        <tr>
                                            <th className="px-3 py-2 text-left border-b">Date</th>
                                            <th className="px-3 py-2 text-left border-b">Prosthesis</th>
                                            <th className="px-3 py-2 text-left border-b">Model</th>
                                            <th className="px-3 py-2 text-right border-b">Events</th>
                                            <th className="px-3 py-2 text-right border-b">Avg Response (ms)</th>
                                            <th className="px-3 py-2 text-right border-b">Signal Quality</th>
                                            <th className="px-3 py-2 text-right border-b">Battery</th>
                                            <th className="px-3 py-2 text-right border-b">Success</th>
                                            <th className="px-3 py-2 text-right border-b">Failed</th>
                                            <th className="px-3 py-2 text-right border-b">Slow</th>
                                            <th className="px-3 py-2 text-right border-b">Low Bat</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {reportData.data.map((row, idx) => (
                                            <tr key={idx} className={idx % 2 === 0 ? 'bg-white' : 'bg-gray-50'}>
                                                <td className="px-3 py-2 border-b">{row.event_date.slice(0, 10)}</td>
                                                <td className="px-3 py-2 border-b">{row.prosthesis_id}</td>
                                                <td className="px-3 py-2 border-b">{row.prosthesis_model}</td>
                                                <td className="px-3 py-2 border-b text-right">{row.total_events}</td>
                                                <td className="px-3 py-2 border-b text-right">{row.avg_response_time_ms.toFixed(1)}</td>
                                                <td className="px-3 py-2 border-b text-right">{row.avg_signal_quality.toFixed(1)}%</td>
                                                <td className="px-3 py-2 border-b text-right">{row.avg_battery_level.toFixed(0)}%</td>
                                                <td className="px-3 py-2 border-b text-right text-green-600">{row.success_rate}</td>
                                                <td className="px-3 py-2 border-b text-right text-red-600">{row.failed_actions_count}</td>
                                                <td className="px-3 py-2 border-b text-right text-yellow-600">{row.slow_responses_count}</td>
                                                <td className="px-3 py-2 border-b text-right text-orange-600">{row.low_battery_events}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                )}

                {/* Technical info */}
                <div className="p-6 bg-white rounded-lg shadow-md">
                    <h2 className="text-lg font-semibold mb-3">Technical Info</h2>
                    <dl className="space-y-2 text-sm font-mono text-gray-700">
                        <div>
                            <dt className="text-gray-500">user_id</dt>
                            <dd>{user.user_id}</dd>
                        </div>
                        <div>
                            <dt className="text-gray-500">username</dt>
                            <dd>{user.username}</dd>
                        </div>
                        <div>
                            <dt className="text-gray-500">email</dt>
                            <dd>{user.email || '—'}</dd>
                        </div>
                        <div>
                            <dt className="text-gray-500">Auth API</dt>
                            <dd>{process.env.REACT_APP_AUTH_API_URL || 'http://localhost:8085'}</dd>
                        </div>
                        <div>
                            <dt className="text-gray-500">Report API</dt>
                            <dd>{process.env.REACT_APP_REPORT_URL || '—'}</dd>
                        </div>
                    </dl>
                    <button
                        onClick={logout}
                        className="mt-4 px-3 py-1.5 text-sm border border-gray-300 rounded hover:bg-gray-50"
                    >
                        Logout
                    </button>
                </div>
            </div>
        </div>
    );
};

export default ReportPage;
