/**
 * University API Dashboard - Упрощенная версия
 */

const API_BASE_URL = 'http://localhost:8080';

// Конфигурация сущностей (локализованная)
const ENTITY_CONFIG = {
    universities: {
        title: 'Университеты',
        endpoint: '/universities',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'name', label: 'Название' }
        ],
        fields: [
            { name: 'name', label: 'Название университета', type: 'text', required: true }
        ]
    },
    departments: {
        title: 'Кафедры',
        endpoint: '/departments',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'name', label: 'Название' },
            { key: 'universityName', label: 'Университет' }
        ],
        fields: [
            { name: 'name', label: 'Название кафедры', type: 'text', required: true },
            { name: 'universityId', label: 'ID Университета', type: 'number', required: true }
        ]
    },
    groups: {
        title: 'Группы',
        endpoint: '/groups',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'name', label: 'Группа' },
            { key: 'universityName', label: 'Университет' }
        ],
        fields: [
            { name: 'name', label: 'Название группы', type: 'text', required: true },
            { name: 'universityId', label: 'ID Университета', type: 'number', required: true }
        ]
    },
    students: {
        title: 'Студенты',
        endpoint: '/students',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'fullName', label: 'ФИО', render: (val, row) => `${row.lastName} ${row.firstName} ${row.middleName || ''}` },
            { key: 'universityName', label: 'Университет' },
            { key: 'groupName', label: 'Группа' }
        ],
        fields: [
            { name: 'lastName', label: 'Фамилия', type: 'text', required: true },
            { name: 'firstName', label: 'Имя', type: 'text', required: true },
            { name: 'middleName', label: 'Отчество', type: 'text' },
            { name: 'universityId', label: 'ID Университета', type: 'number', required: true },
            { name: 'groupId', label: 'ID Группы', type: 'number', required: true }
        ]
    },
    teachers: {
        title: 'Преподаватели',
        endpoint: '/teachers',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'fullName', label: 'ФИО', render: (val, row) => `${row.lastName} ${row.firstName} ${row.middleName || ''}` },
            { key: 'universityName', label: 'Университет' },
            { key: 'departmentName', label: 'Кафедра' }
        ],
        fields: [
            { name: 'lastName', label: 'Фамилия', type: 'text', required: true },
            { name: 'firstName', label: 'Имя', type: 'text', required: true },
            { name: 'middleName', label: 'Отчество', type: 'text' },
            { name: 'universityId', label: 'ID Университета', type: 'number', required: true },
            { name: 'departmentId', label: 'ID Кафедры', type: 'number', required: true }
        ]
    },
    projects: {
        title: 'Проекты',
        endpoint: '/projects',
        hasDetails: true,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'title', label: 'Заголовок' },
            { key: 'status', label: 'Статус', render: val => `<span class="badge">${val}</span>` },
            { key: 'deadline', label: 'Дедлайн' }
        ],
        fields: [
            { name: 'title', label: 'Заголовок', type: 'text', required: true },
            { name: 'description', label: 'Описание', type: 'textarea' },
            { name: 'status', label: 'Статус', type: 'select', options: ['planning', 'active', 'completed'] },
            { name: 'deadline', label: 'Дедлайн', type: 'date' }
        ]
    },
    subjects: {
        title: 'Предметы',
        endpoint: '/subjects',
        hasDetails: false,
        columns: [
            { key: 'id', label: 'ID' },
            { key: 'name', label: 'Название' }
        ],
        fields: [
            { name: 'name', label: 'Название предмета', type: 'text', required: true }
        ]
    }
};

const state = {
    currentEntity: 'universities',
    data: [],
    editingId: null,
    currentDetailId: null
};

const els = {
    navItems: document.querySelectorAll('.nav-item'),
    tableHead: document.getElementById('table-head'),
    tableBody: document.getElementById('table-body'),
    noData: document.getElementById('no-data'),
    title: document.getElementById('current-entity-title'),
    addBtn: document.getElementById('add-btn'),
    refreshBtn: document.getElementById('refresh-btn'),
    modal: document.getElementById('modal'),
    modalTitle: document.getElementById('modal-title'),
    form: document.getElementById('entity-form'),
    formFields: document.getElementById('form-fields'),
    
    detailsModal: document.getElementById('details-modal'),
    detailsContent: document.getElementById('details-content'),
    projectParticipantsSection: document.getElementById('project-participants-section'),
    participantsBody: document.getElementById('participants-body'),
    addParticipantBtn: document.getElementById('add-participant-btn'),
    newParticipantId: document.getElementById('new-participant-id')
};

async function apiCall(endpoint, options = {}) {
    const url = `${API_BASE_URL}${endpoint}`;
    try {
        const response = await fetch(url, {
            ...options,
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            }
        });

        if (response.ok) {
            if (response.status === 204) return null;
            return await response.json();
        } else {
            const res = await response.json().catch(() => ({}));
            const msg = res.message || res.error || `Ошибка ${response.status}`;
            throw new Error(msg);
        }
    } catch (err) {
        console.error(err);
        throw err;
    }
}

function renderTable() {
    const config = ENTITY_CONFIG[state.currentEntity];
    
    // Заголовок
    els.tableHead.innerHTML = '';
    config.columns.forEach(col => {
        const th = document.createElement('th');
        th.textContent = col.label;
        els.tableHead.appendChild(th);
    });
    const actionTh = document.createElement('th');
    actionTh.textContent = 'Действия';
    actionTh.style.textAlign = 'right';
    els.tableHead.appendChild(actionTh);

    // Тело
    els.tableBody.innerHTML = '';
    if (state.data.length === 0) {
        els.noData.classList.remove('hidden');
    } else {
        els.noData.classList.add('hidden');
        state.data.forEach(item => {
            const tr = document.createElement('tr');
            tr.dataset.id = item.id;
            config.columns.forEach(col => {
                const td = document.createElement('td');
                if (col.render) {
                    td.innerHTML = col.render(col.key ? item[col.key] : item, item);
                } else {
                    td.textContent = item[col.key] || '-';
                }
                tr.appendChild(td);
            });

            const actionsTd = document.createElement('td');
            actionsTd.style.textAlign = 'right';
            actionsTd.innerHTML = `
                <button class="btn action-btn edit-btn" data-id="${item.id}">Ред.</button>
                <button class="btn action-btn btn-danger delete-btn" data-id="${item.id}">Удалить</button>
            `;
            tr.appendChild(actionsTd);
            els.tableBody.appendChild(tr);
        });
    }
}

async function fetchData() {
    try {
        state.data = await apiCall(ENTITY_CONFIG[state.currentEntity].endpoint);
    } catch (err) {
        state.data = [];
        alert('Не удалось загрузить данные: ' + err.message);
    }
    renderTable();
}

/**
 * Рендер детальной информации
 */
async function openDetails(id) {
    if (!ENTITY_CONFIG[state.currentEntity].hasDetails) return;
    
    state.currentDetailId = id;
    try {
        const url = `${ENTITY_CONFIG[state.currentEntity].endpoint}/${id}`;
        const data = await apiCall(url);
        
        els.detailsContent.innerHTML = '';
        
        function renderValue(val) {
            if (Array.isArray(val)) {
                return val.map(i => (typeof i === 'object' && i !== null ? (i.name || i.fullName || i.id) : i)).join(', ') || 'нет';
            }
            if (typeof val === 'object' && val !== null) {
                return Object.entries(val).map(([k, v]) => `${k}: ${v}`).join('<br>');
            }
            return val;
        }

        Object.entries(data).forEach(([key, value]) => {
            if (key === 'participants') return; // Пропускаем, так как есть отдельная таблица
            
            const div = document.createElement('div');
            div.className = 'detail-row';
            div.innerHTML = `<span class="detail-label">${key}:</span> <span class="detail-value">${renderValue(value)}</span>`;
            els.detailsContent.appendChild(div);
        });

        // Специфично для проектов - редактор участников
        if (state.currentEntity === 'projects') {
            await renderProjectParticipants(id);
            els.projectParticipantsSection.classList.remove('hidden');
        } else {
            els.projectParticipantsSection.classList.add('hidden');
        }

        els.detailsModal.classList.remove('hidden');
    } catch (err) {
        alert('Ошибка при загрузке деталей: ' + err.message);
    }
}

async function renderProjectParticipants(projectId) {
    try {
        const participants = await apiCall(`/projects/${projectId}/participants`);
        els.participantsBody.innerHTML = '';
        participants.forEach(p => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${p.fullName}</td>
                <td>${p.groupName}</td>
                <td><input type="number" class="grade-input" data-sid="${p.studentId}" value="${p.grade || 0}"></td>
                <td><button class="btn btn-danger remove-participant" data-sid="${p.studentId}">Выгнать</button></td>
            `;
            els.participantsBody.appendChild(tr);
        });
    } catch (err) {
        console.error('Ошибка участников:', err);
    }
}

function closeDetails() {
    els.detailsModal.classList.add('hidden');
    state.currentDetailId = null;
}

function openModal(id = null) {
    state.editingId = id;
    const config = ENTITY_CONFIG[state.currentEntity];
    els.modalTitle.textContent = id ? 'Редактировать' : 'Добавить';
    
    els.formFields.innerHTML = '';
    const item = id ? state.data.find(d => d.id == id) : {};

    config.fields.forEach(f => {
        const group = document.createElement('div');
        group.className = 'form-group';
        
        let inputHtml = '';
        if (f.type === 'select') {
            inputHtml = `<select name="${f.name}" ${f.required ? 'required' : ''}>
                ${f.options.map(opt => `<option value="${opt}" ${item[f.name] === opt ? 'selected' : ''}>${opt}</option>`).join('')}
            </select>`;
        } else if (f.type === 'textarea') {
            inputHtml = `<textarea name="${f.name}" rows="3">${item[f.name] || ''}</textarea>`;
        } else {
            inputHtml = `<input type="${f.type}" name="${f.name}" value="${item[f.name] || ''}" ${f.required ? 'required' : ''}>`;
        }

        group.innerHTML = `<label>${f.label}</label>${inputHtml}`;
        els.formFields.appendChild(group);
    });

    els.modal.classList.remove('hidden');
}

function closeModal() {
    els.modal.classList.add('hidden');
    state.editingId = null;
    els.form.reset();
}

// Слушатели событий
els.navItems.forEach(item => {
    item.addEventListener('click', (e) => {
        e.preventDefault();
        els.navItems.forEach(ni => ni.classList.remove('active'));
        item.classList.add('active');
        state.currentEntity = item.dataset.entity;
        els.title.textContent = ENTITY_CONFIG[state.currentEntity].title;
        fetchData();
    });
});

els.refreshBtn.addEventListener('click', fetchData);
els.addBtn.addEventListener('click', () => openModal());

// Закрытие по клику в пустое место
window.addEventListener('click', (e) => {
    if (e.target === els.modal) closeModal();
    if (e.target === els.detailsModal) closeDetails();
});

els.tableBody.addEventListener('click', async (e) => {
    const editBtn = e.target.closest('.edit-btn');
    const deleteBtn = e.target.closest('.delete-btn');
    const tr = e.target.closest('tr');

    if (editBtn) {
        openModal(editBtn.dataset.id);
        return;
    }

    if (deleteBtn) {
        if (confirm('Удалить эту запись?')) {
            try {
                await apiCall(`${ENTITY_CONFIG[state.currentEntity].endpoint}/${deleteBtn.dataset.id}`, { method: 'DELETE' });
                fetchData();
            } catch (err) {
                alert('Ошибка удаления: ' + err.message);
            }
        }
        return;
    }

    if (tr && tr.dataset.id) {
        openDetails(tr.dataset.id);
    }
});

// Логика редактора участников
els.addParticipantBtn.addEventListener('click', async () => {
    const sid = els.newParticipantId.value;
    if (!sid) return;
    try {
        await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, { method: 'POST' });
        els.newParticipantId.value = '';
        await renderProjectParticipants(state.currentDetailId);
        fetchData(); // Обновить таблицу проектов (средний балл и т.д.)
    } catch (err) {
        alert('Не удалось добавить: ' + err.message);
    }
});

els.participantsBody.addEventListener('click', async (e) => {
    const removeBtn = e.target.closest('.remove-participant');
    if (removeBtn) {
        const sid = removeBtn.dataset.sid;
        try {
            await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, { method: 'DELETE' });
            await renderProjectParticipants(state.currentDetailId);
            fetchData();
        } catch (err) {
            alert('Ошибка удаления: ' + err.message);
        }
    }
});

els.participantsBody.addEventListener('change', async (e) => {
    if (e.target.classList.contains('grade-input')) {
        const sid = e.target.dataset.sid;
        const grade = e.target.value;
        try {
            await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, { 
                method: 'PATCH',
                body: JSON.stringify({ grade: Number(grade) })
            });
            fetchData();
        } catch (err) {
            alert('Ошибка оценки: ' + err.message);
        }
    }
});

els.form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(els.form);
    const payload = {};
    formData.forEach((value, key) => {
        const fConfig = ENTITY_CONFIG[state.currentEntity].fields.find(f => f.name === key);
        payload[key] = (fConfig && fConfig.type === 'number') ? Number(value) : value;
    });

    const method = state.editingId ? 'PATCH' : 'POST';
    const url = state.editingId ? `${ENTITY_CONFIG[state.currentEntity].endpoint}/${state.editingId}` : ENTITY_CONFIG[state.currentEntity].endpoint;

    try {
        await apiCall(url, { method, body: JSON.stringify(payload) });
        closeModal();
        fetchData();
    } catch (err) {
        alert('Ошибка сохранения: ' + err.message);
    }
});

fetchData();
