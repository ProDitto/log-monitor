import { searchLogs } from './api.js';
import { renderLogTable, showNotification, toggleLoadingSpinner } from './ui.js';

document.addEventListener('DOMContentLoaded', () => {
    const searchForm = document.getElementById('search-form');
    const logContainer = document.getElementById('log-container');

    if (!localStorage.getItem('authToken')) {
        window.location.href = '/login';
        return;
    }

    if (searchForm) {
        searchForm.addEventListener('submit', async (e) => {
            e.preventDefault();
            const queryInput = document.getElementById('search-query');
            const query = queryInput.value;

            toggleLoadingSpinner(true);
            logContainer.innerHTML = ''; // Clear previous results

            try {
                const result = await searchLogs(query, { start: '1h', end: 'now' });
                renderLogTable(logContainer, result.logs);
            } catch (error) {
                showNotification(`Error: ${error.message}`, 'error');
            } finally {
                toggleLoadingSpinner(false);
            }
        });
    }

    // Initial load of logs
    searchForm.dispatchEvent(new Event('submit'));
});

