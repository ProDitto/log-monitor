export function renderLogTable(container, logs) {
    if (!logs || logs.length === 0) {
        container.innerHTML = `<p class="text-center text-gray-500 p-8">No logs found for this query.</p>`;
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
        </tbody>
    `;

    const tbody = table.querySelector('tbody');
    logs.forEach(log => {
        const row = createLogRow(log);
        tbody.appendChild(row);
    });

    container.innerHTML = '';
    container.appendChild(table);
}

function createLogRow(log) {
    const row = document.createElement('tr');
    const severityClass = getSeverityClass(log.Severity);
    row.innerHTML = `
        <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 font-mono">${new Date(log.Timestamp).toLocaleString()}</td>
        <td class="px-6 py-4 whitespace-nowrap text-sm">
            <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${severityClass}">
                ${log.Severity.toUpperCase()}
            </span>
        </td>
        <td class="px-6 py-4 whitespace-normal text-sm text-gray-800 font-mono break-words">${log.Message}</td>
    `;
    return row;
}

export function prependLogRow(tableContainer, log) {
    let tbody = tableContainer.querySelector('tbody');
    // If table doesn't exist, create it
    if (!tbody) {
        renderLogTable(tableContainer, [log]);
        return;
    }
    // If table exists but was empty, remove the "No logs found" message
    if (tbody.children.length === 0 && tableContainer.querySelector('p')) {
        tableContainer.innerHTML = '';
        renderLogTable(tableContainer, [log]);
        return;
    }

    const row = createLogRow(log);
    tbody.prepend(row);
}


function getSeverityClass(severity) {
    switch (severity?.toUpperCase()) {
        case 'ERROR':
            return 'bg-red-100 text-red-800';
        case 'WARN':
        case 'WARNING':
            return 'bg-yellow-100 text-yellow-800';
        case 'INFO':
            return 'bg-blue-100 text-blue-800';
        case 'DEBUG':
            return 'bg-green-100 text-green-800';
        default:
            return 'bg-gray-100 text-gray-800';
    }
}

export function showNotification(message, type = 'info') {
    const notification = document.getElementById('notification');
    if (!notification) return;

    notification.textContent = message;
    notification.className = 'fixed bottom-5 right-5 p-4 rounded-lg shadow-lg text-white z-50 transition-opacity duration-300';

    if (type === 'error') {
        notification.classList.add('bg-red-500');
    } else {
        notification.classList.add('bg-blue-500');
    }

    notification.classList.remove('opacity-0');

    setTimeout(() => {
        notification.classList.add('opacity-0');
    }, 3000);
}

export function toggleLoadingSpinner(show) {
    const spinner = document.getElementById('loading-spinner');
    if (spinner) {
        if (show) {
            spinner.classList.remove('hidden');
        } else {
            spinner.classList.add('hidden');
        }
    }
}

