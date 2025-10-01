function getAuthToken() {
    return localStorage.getItem('authToken');
}

async function fetchWithAuth(url, options = {}) {
    const token = getAuthToken();
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers,
    };

    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }

    const response = await fetch(url, { ...options, headers });

    if (response.status === 401) {
        // Token is invalid or expired, redirect to login
        localStorage.removeItem('authToken');
        window.location.href = '/login';
        throw new Error('Unauthorized');
    }

    if (!response.ok) {
        const errorData = await response.json().catch(() => ({ message: 'An unknown error occurred' }));
        throw new Error(errorData.message || `HTTP error! status: ${response.status}`);
    }

    return response.json();
}

export async function searchLogs(query, timeRange) {
    console.log('Searching logs with query:', query, 'and time range:', timeRange);
    // This is a placeholder. The actual API endpoint doesn't exist yet.
    // We simulate a delay and return mock data.
    return new Promise(resolve => {
        setTimeout(() => {
            resolve({
                logs: [
                    { id: 1, timestamp: new Date().toISOString(), severity: 'INFO', message: 'User logged in successfully', fields: { userId: 'user-123' } },
                    { id: 2, timestamp: new Date().toISOString(), severity: 'WARN', message: 'API rate limit approaching', fields: { tenantId: 'tenant-abc' } },
                    { id: 3, timestamp: new Date().toISOString(), severity: 'ERROR', message: 'Database connection failed', fields: { error: 'timeout' } },
                ],
                nextCursor: 'cursor-xyz',
            });
        }, 500);
    });
    // Example of what the real call would look like:
    // const params = new URLSearchParams({ query, start: timeRange.start, end: timeRange.end });
    // return fetchWithAuth(`/api/v1/search?${params.toString()}`);
}

export function tailLogs(filters, onMessage) {
    console.log('Tailing logs with filters:', filters);
    // This is a placeholder. The actual SSE endpoint doesn't exist yet.
    const eventSource = new EventSource(`/api/v1/tail?filter=${encodeURIComponent(JSON.stringify(filters))}`);
    
    eventSource.onmessage = (event) => {
        onMessage(JSON.parse(event.data));
    };

    eventSource.onerror = (err) => {
        console.error('EventSource failed:', err);
        eventSource.close();
    };

    return eventSource; // Return the source so it can be closed later
}

