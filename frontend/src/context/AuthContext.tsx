import React, { createContext, useCallback, useContext, useEffect, useState } from 'react';

// Base URL for auth API: with nginx proxy use http://localhost:3000/api/auth; direct use http://localhost:8085/api
const AUTH_API_BASE = process.env.REACT_APP_AUTH_API_URL || 'http://localhost:3000/api/auth';

export interface User {
  user_id: string;
  username: string;
  email: string;
}

interface AuthState {
  user: User | null;
  loading: boolean;
  error: string | null;
  checkAuth: () => Promise<void>;
  logout: () => Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const checkAuth = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await fetch(`${AUTH_API_BASE}/me`, {
        method: 'GET',
        credentials: 'include',
      });
      if (res.ok) {
        const data = await res.json();
        setUser({ user_id: data.user_id, username: data.username, email: data.email || '' });
      } else {
        setUser(null);
        // Redirect to login on 401 or when status is opaque (0) due to CORS
        if (res.status === 401 || res.status === 0) {
          const returnUrl = encodeURIComponent(window.location.href);
          window.location.assign(`${AUTH_API_BASE}/login?return_url=${returnUrl}`);
          return;
        }
        setError(`Auth check failed: ${res.status}`);
      }
    } catch (err) {
      setUser(null);
      setError(err instanceof Error ? err.message : 'Auth check failed');
    } finally {
      setLoading(false);
    }
  }, []);

  const logout = useCallback(async () => {
    try {
      await fetch(`${AUTH_API_BASE}/logout`, {
        method: 'POST',
        credentials: 'include',
      });
    } finally {
      setUser(null);
    }
  }, []);

  useEffect(() => {
    checkAuth();
  }, [checkAuth]);

  return (
    <AuthContext.Provider value={{ user, loading, error, checkAuth, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used within AuthProvider');
  return ctx;
}
