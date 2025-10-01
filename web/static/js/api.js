import { showNotification } from './ui.js';

function getAuthToken() {
    return localStorage.getItem('authToken');
}

async function fetchWithAuth(url, options = {}) {
    const token = getAuthToken();
    if (!token) {
        window.location.href = '/login';
        return;
    }

    const headers = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
        ...options.headers,
    };

    try {
        const response = await fetch(url, { ...options, headers });

        if (response.status === 401) {
            localStorage.removeItem('authToken');
            window.location.href = '/login';
            throw new Error('Unauthorized');
        }

        if (!response.ok) {
            const errorData = await response.json().catch(() => ({ message: 'An unknown error occurred' }));
            throw new Error(errorData.message || `HTTP error! status: ${response.status}`);
        }

        return response;
    } catch (error) {
        console.error('Fetch error:', error);
        showNotification(error.message, 'error');
        throw error;
    }
}

export async function searchLogs(query, timeRange) {
    toggleLoadingSpinner(true);
    try {
        // Default to last 1 hour if not specified
        const start = timeRange?.start || new Date(Date.now() - 60 * 60 * 1000).toISOString();
        const end = timeRange?.end || new Date().toISOString();

        const params = new URLSearchParams({
            query: query,
            start: start,
            end: end,
            limit: 100,
        });

        const response = await fetchWithAuth(`/api/v1/search?${params.toString()}`);
        const data = await response.json();
        return data.Logs || []; // The backend search result is nested
    } catch (error) {
        console.error('Failed to search logs:', error);
        showNotification('Failed to search logs. Please try again.', 'error');
        return []; // Return empty array on failure
    } finally {
        toggleLoadingSpinner(false);
    }
}

export function tailLogs(filters, onMessage, onError) {
    const token = getAuthToken();
    if (!token) {
        window.location.href = '/login';
        return null;
    }

    const params = new URLSearchParams({
        auth_token: token,
        ...filters
    });

    const eventSource = new EventSource(`/api/v1/tail?${params.toString()}`);

    eventSource.onmessage = (event) => {
        try {
            const log = JSON.parse(event.data);
            onMessage(log);
        } catch (e) {
            console.error("Failed to parse incoming log event:", e);
        }
    };

    eventSource.onerror = (err) => {
        console.error("EventSource failed:", err);
        showNotification('Live tail connection lost. Please refresh.', 'error');
        if (onError) {
            onError(err);
        }
        eventSource.close();
    };

    console.log("Started log tailing...");
    return eventSource;
}

