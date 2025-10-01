export function renderLogTable(container, logs) {
    if (!logs || logs.length === 0) {
        container.innerHTML = '<p class="text-center text-gray-500 py-8">No logs found.</p>';
        return;
    }

    const table = document.createElement('table');
    table.className = 'min-w-full divide-y divide-gray-200';
    
    table.innerHTML = `
        <thead class="bg-gray-50">
            <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Timestamp</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Severity</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Message</th>
            </tr>
        </thead>
        <tbody class="bg-white divide-y divide-gray-200">
            ${logs.map(log => `
                <tr class="hover:bg-gray-50">
                    <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 font-mono">${new Date(log.timestamp).toLocaleString()}</td>
                    <td class="px-6 py-4 whitespace-nowrap text-sm">
                        <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${getSeverityClass(log.severity)}">
                            ${log.severity}
                        </span>
                    </td>
                    <td class="px-6 py-4 whitespace-normal text-sm text-gray-900 font-mono">${log.message}</td>
                </tr>
            `).join('')}
        </tbody>
    `;
    container.appendChild(table);
}

function getSeverityClass(severity) {
    switch (severity.toUpperCase()) {
        case 'ERROR': return 'bg-red-100 text-red-800';
        case 'WARN': return 'bg-yellow-100 text-yellow-800';
        case 'INFO': return 'bg-blue-100 text-blue-800';
        default: return 'bg-gray-100 text-gray-800';
    }
}

export function showNotification(message, type = 'info') {
    const notification = document.getElementById('notification');
    if (!notification) return;

    const colorClass = type === 'error' ? 'bg-red-500' : 'bg-blue-500';
    notification.className = `fixed bottom-5 right-5 p-4 rounded-lg text-white ${colorClass} shadow-lg transition-opacity duration-300`;
    notification.textContent = message;
    notification.style.opacity = 1;

    setTimeout(() => {
        notification.style.opacity = 0;
    }, 3000);
}

export function toggleLoadingSpinner(show) {
    const spinner = document.getElementById('loading-spinner');
    if (spinner) {
        spinner.classList.toggle('hidden', !show);
    }
}

