import { searchLogs, tailLogs } from './api.js';
import { renderLogTable, showNotification, toggleLoadingSpinner, prependLogRow } from './ui.js';

document.addEventListener('DOMContentLoaded', () => {
    if (!localStorage.getItem('authToken')) {
        window.location.href = '/login';
        return;
    }

    const searchForm = document.getElementById('search-form');
    const searchQueryInput = document.getElementById('search-query');
    const logContainer = document.getElementById('log-container');
    const tailToggle = document.getElementById('tail-toggle');
    const searchButton = searchForm.querySelector('button[type="submit"]');

    let tailer = null;

    const performSearch = async () => {
        const query = searchQueryInput.value;
        toggleLoadingSpinner(true);
        logContainer.innerHTML = ''; // Clear previous results
        try {
            const logs = await searchLogs(query);
            renderLogTable(logContainer, logs);
        } catch (error) {
            showNotification('Error fetching logs.', 'error');
        } finally {
            toggleLoadingSpinner(false);
        }
    };

    searchForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        if (tailer) {
            showNotification('Disable Live Tail to perform a new search.', 'info');
            return;
        }
        await performSearch();
    });

    tailToggle.addEventListener('change', (e) => {
        if (e.target.checked) {
            // Start tailing
            searchButton.disabled = true;
            searchQueryInput.disabled = true;
            logContainer.innerHTML = ''; // Clear search results
            showNotification('Live tail started.', 'info');

            tailer = tailLogs({}, (log) => {
                prependLogRow(logContainer, log);
            }, () => {
                // On error, reset the UI
                tailToggle.checked = false;
                searchButton.disabled = false;
                searchQueryInput.disabled = false;
                tailer = null;
            });
        } else {
            // Stop tailing
            if (tailer) {
                tailer.close();
                tailer = null;
                console.log("Stopped log tailing.");
                showNotification('Live tail stopped.', 'info');
            }
            searchButton.disabled = false;
            searchQueryInput.disabled = false;
        }
    });

    // Perform an initial search on page load
    performSearch();
});

