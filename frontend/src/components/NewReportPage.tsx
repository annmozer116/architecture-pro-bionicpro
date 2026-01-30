import React, { useState } from 'react';
import { useAuth } from '../context/AuthContext';

const ReportPage: React.FC = () => {
    const { user, loading, error, checkAuth, logout } = useAuth();
    const [reportLoading, setReportLoading] = useState(false);
    const [reportError, setReportError] = useState<string | null>(null);

    const downloadReport = async () => {
        const apiUrl = process.env.REACT_APP_API_URL;
        if (!apiUrl) {
            setReportError('REACT_APP_API_URL is not set');
            return;
        }

        try {
            setReportLoading(true);
            setReportError(null);

            const response = await fetch(`${apiUrl}/reports`, {
                credentials: 'include',
            });

            if (!response.ok) {
                throw new Error(response.status === 401 ? 'Not authenticated' : `Request failed: ${response.status}`);
            }
            // TODO: handle blob/download if API returns file
        } catch (err) {
            setReportError(err instanceof Error ? err.message : 'An error occurred');
        } finally {
            setReportLoading(false);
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
            <div className="w-full max-w-2xl space-y-6">
                <div className="p-6 bg-white rounded-lg shadow-md">
                    <h1 className="text-2xl font-bold mb-6">Usage Reports</h1>

                    <button
                        onClick={downloadReport}
                        disabled={reportLoading}
                        className={`px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 ${reportLoading ? 'opacity-50 cursor-not-allowed' : ''}`}
                    >
                        {reportLoading ? 'Generating Report...' : 'Download Report'}
                    </button>

                    {reportError && (
                        <div className="mt-4 p-4 bg-red-100 text-red-700 rounded">
                            {reportError}
                        </div>
                    )}
                </div>

                <div className="p-6 bg-white rounded-lg shadow-md">
                    <h2 className="text-lg font-semibold mb-3">Technical info</h2>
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
                            <dt className="text-gray-500">Auth API</dt>
                            <dd>{process.env.REACT_APP_AUTH_API_URL || 'http://localhost:8085'}</dd>
                        </div>
                        <div>
                            <dt className="text-gray-500">Report API</dt>
                            <dd>{process.env.REACT_APP_API_URL || '—'}</dd>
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
