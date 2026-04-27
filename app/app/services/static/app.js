/**
 * University API Dashboard - SSR Optimized Version
 */

const API_BASE_URL = ''; // Now on the same server

// Конфигурация полей для форм
const ENTITY_CONFIG = {
    universities: {
        endpoint: '/universities',
        fields: [
            { name: 'name', label: 'Название университета', type: 'text', required: true }
        ]
    },
    students: {
        endpoint: '/students',
        fields: [
            { name: 'lastName', label: 'Фамилия', type: 'text', required: true },
            { name: 'firstName', label: 'Имя', type: 'text', required: true },
            { name: 'middleName', label: 'Отчество', type: 'text' },
            { name: 'universityId', label: 'Университет', type: 'dynamic_select', ref: 'universities', required: true },
            { name: 'groupId', label: 'Группа', type: 'dynamic_select', ref: 'groups', dependsOn: 'universityId', required: true }
        ]
    },
    teachers: {
        endpoint: '/teachers',
        fields: [
            { name: 'lastName', label: 'Фамилия', type: 'text', required: true },
            { name: 'firstName', label: 'Имя', type: 'text', required: true },
            { name: 'middleName', label: 'Отчество', type: 'text' },
            { name: 'universityId', label: 'Университет', type: 'dynamic_select', ref: 'universities', required: true },
            { name: 'departmentId', label: 'Кафедра', type: 'dynamic_select', ref: 'departments', dependsOn: 'universityId', required: true }
        ]
    },
    projects: {
        endpoint: '/projects',
        fields: [
            { name: 'title', label: 'Заголовок', type: 'text', required: true },
            { name: 'description', label: 'Описание', type: 'textarea' },
            { name: 'status', label: 'Статус', type: 'select', options: ['planning', 'in_progress', 'completed', 'cancelled'] },
            { name: 'deadline', label: 'Дедлайн', type: 'date' },
            { name: 'owner_id', label: 'Руководитель', type: 'dynamic_select', ref: 'teachers', required: true }
        ]
    },
    departments: {
        endpoint: '/departments',
        fields: [
            { name: 'name', label: 'Название кафедры', type: 'text', required: true },
            { name: 'universityId', label: 'Университет', type: 'dynamic_select', ref: 'universities', required: true }
        ]
    },
    groups: {
        endpoint: '/groups',
        fields: [
            { name: 'name', label: 'Название группы', type: 'text', required: true },
            { name: 'universityId', label: 'Университет', type: 'dynamic_select', ref: 'universities', required: true }
        ]
    },
    subjects: {
        endpoint: '/subjects',
        fields: [
            { name: 'name', label: 'Название предмета', type: 'text', required: true }
        ]
    }
};

// Словарь для перевода ключей API в понятные метки
const LABEL_MAP = {
    id: 'ID',
    fullName: 'ФИО',
    name: 'Название',
    title: 'Заголовок',
    description: 'Описание',
    status: 'Статус',
    deadline: 'Дедлайн',
    ownerName: 'Руководитель',
    universityName: 'Университет',
    departmentName: 'Кафедра',
    groupName: 'Группа',
    addedAt: 'Дата добавления',
    subjects: 'Предметы',
    averageGpa: 'Средний GPA',
    teachersCount: 'Кол-во преподавателей',
    studentsCount: 'Кол-во студентов',
    groupsCount: 'Кол-во групп',
    projectId: 'ID Проекта',
    studentId: 'ID Студента',
    participantsCount: 'Участников',
    averageGrade: 'Средняя оценка'
};

const state = {
    currentEntity: window.location.pathname.substring(1) || 'universities',
    editingId: null,
    currentDetailId: null
};

// Элементы
const els = {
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

// API Helper
async function apiCall(endpoint, options = {}) {
    const url = `${API_BASE_URL}/api${endpoint}`;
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
            throw new Error(res.error || `Ошибка ${response.status}`);
        }
    } catch (err) {
        console.error(err);
        throw err;
    }
}

// Функции для экспорта в HTML
window.viewDetails = async (entity, id) => {
    state.currentEntity = entity;
    state.currentDetailId = id;
    try {
        const data = await apiCall(`/${entity}/${id}`);
        renderDetails(data);
        if (entity === 'projects') await renderProjectParticipants(id);
        els.detailsModal.classList.remove('hidden');
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
};

window.editEntity = async (entity, id) => {
    state.currentEntity = entity;
    state.editingId = id;
    els.modalTitle.textContent = 'Редактировать';

    try {
        const item = await apiCall(`/${entity}/${id}`);
        renderForm(entity, item);
        els.modal.classList.remove('hidden');
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
};

window.deleteEntity = async (entity, id) => {
    if (!confirm('Удалить эту запись?')) return;
    try {
        await apiCall(`/${entity}/${id}`, { method: 'DELETE' });
        location.reload();
    } catch (err) {
        alert('Ошибка удаления: ' + err.message);
    }
};

window.closeModal = (id) => {
    document.getElementById(id).classList.add('hidden');
};

// Вспомогательные функции отрисовки
function renderDetails(data) {
    els.detailsContent.innerHTML = '';
    Object.entries(data).forEach(([key, value]) => {
        if (key === 'participants') return;
        const div = document.createElement('div');
        div.className = 'detail-row';

        const label = LABEL_MAP[key] || key;

        // Умный рендер значений
        let formattedValue = '—';
        if (Array.isArray(value)) {
            formattedValue = value.map(i => {
                if (typeof i === 'object' && i !== null) {
                    return i.title || i.name || i.fullName || i.id;
                }
                return i;
            }).join(', ') || 'нет';
        } else if (value !== null && value !== undefined) {
            formattedValue = value;
        }

        div.innerHTML = `<span class="detail-label">${label}:</span> <span class="detail-value">${formattedValue}</span>`;
        els.detailsContent.appendChild(div);
    });
}

state.dataCache = {};

async function fetchRelatedData(entity) {
    if (state.dataCache[entity]) return state.dataCache[entity];
    try {
        const data = await apiCall(`/${entity}`);
        state.dataCache[entity] = data;
        return data;
    } catch (err) {
        console.error(`Failed to fetch ${entity}:`, err);
        return [];
    }
}

async function renderForm(entity, item = {}) {
    els.formFields.innerHTML = 'Загрузка...';
    const config = ENTITY_CONFIG[entity];
    if (!config) return;

    const fieldsHtml = await Promise.all(config.fields.map(async f => {
        let inputHtml = '';
        if (f.type === 'dynamic_select') {
            const data = await fetchRelatedData(f.ref);
            inputHtml = `<select name="${f.name}" data-ref="${f.ref}" ${f.dependsOn ? `data-depends-on="${f.dependsOn}" disabled` : ''}>
                <option value="">Выберите...</option>
                ${data.filter(opt => !f.dependsOn).map(opt => `<option value="${opt.id}" ${item[f.name] == opt.id ? 'selected' : ''}>${opt.name || opt.title || opt.fullName}</option>`).join('')}
            </select>`;
        } else if (f.type === 'select') {
            inputHtml = `<select name="${f.name}">
                ${f.options.map(opt => `<option value="${opt}" ${item[f.name] === opt ? 'selected' : ''}>${opt}</option>`).join('')}
            </select>`;
        } else if (f.type === 'textarea') {
            inputHtml = `<textarea name="${f.name}">${item[f.name] || ''}</textarea>`;
        } else {
            inputHtml = `<input type="${f.type}" name="${f.name}" value="${item[f.name] || ''}" ${f.required ? 'required' : ''}>`;
        }
        return `<div class="form-group"><label>${f.label}</label>${inputHtml}</div>`;
    }));

    els.formFields.innerHTML = fieldsHtml.join('');

    // Настройка зависимых списков
    config.fields.forEach(f => {
        if (f.dependsOn) {
            const parentSelect = els.formFields.querySelector(`select[name="${f.dependsOn}"]`);
            const childSelect = els.formFields.querySelector(`select[name="${f.name}"]`);

            const updateChild = () => {
                const parentId = parentSelect.value;
                if (!parentId) {
                    childSelect.innerHTML = '<option value="">Выберите...</option>';
                    childSelect.disabled = true;
                    return;
                }
                const allData = state.dataCache[f.ref] || [];
                const filtered = allData.filter(d => d.universityId == parentId);
                childSelect.innerHTML = '<option value="">Выберите...</option>' +
                    filtered.map(opt => `<option value="${opt.id}" ${item[f.name] == opt.id ? 'selected' : ''}>${opt.name || opt.fullName}</option>`).join('');
                childSelect.disabled = false;
            };

            parentSelect.addEventListener('change', updateChild);
            if (parentSelect.value) updateChild(); // Если уже выбрано (при редактировании)
        }
    });
}

// Обработка формы
els.form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const formData = new FormData(els.form);
    const payload = {};
    formData.forEach((v, k) => {
        const config = ENTITY_CONFIG[state.currentEntity];
        const f = config.fields.find(field => field.name === k);
        if (f && (f.type === 'number' || f.type === 'dynamic_select')) {
            payload[k] = v ? Number(v) : null;
        } else {
            payload[k] = v;
        }
    });

    const method = state.editingId ? 'PATCH' : 'POST';
    const endpoint = state.editingId ? `/${state.currentEntity}/${state.editingId}` : `/${state.currentEntity}`;

    try {
        await apiCall(endpoint, { method, body: JSON.stringify(payload) });
        location.reload();
    } catch (err) {
        alert('Ошибка сохранения: ' + err.message);
    }
});

// Закрытие по клику вне окна
window.addEventListener('click', (e) => {
    if (e.target === els.modal) closeModal('modal');
    if (e.target === els.detailsModal) closeModal('details-modal');
});

// Кнопка добавить
document.getElementById('add-btn')?.addEventListener('click', () => {
    state.editingId = null;
    els.modalTitle.textContent = 'Добавить';
    renderForm(state.currentEntity);
    els.modal.classList.remove('hidden');
});

// Участники проектов
async function renderProjectParticipants(id) {
    try {
        const participants = await apiCall(`/projects/${id}/participants`);
        els.participantsBody.innerHTML = participants.map(p => `
            <tr>
                <td>${p.fullName}</td>
                <td>${p.groupName}</td>
                <td><input type="number" class="grade-input" value="${p.grade || 0}" onchange="updateGrade(${p.studentId}, this.value)"></td>
                <td><button class="btn btn-danger" onclick="removeParticipant(${p.studentId})">Выгнать</button></td>
            </tr>
        `).join('');
        els.projectParticipantsSection.classList.remove('hidden');
    } catch (err) { }
}

window.updateGrade = async (sid, grade) => {
    try {
        await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, {
            method: 'PATCH',
            body: JSON.stringify({ grade: Number(grade) })
        });
    } catch (err) { alert(err.message); }
};

window.removeParticipant = async (sid) => {
    try {
        await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, { method: 'DELETE' });
        renderProjectParticipants(state.currentDetailId);
    } catch (err) { alert(err.message); }
};

els.addParticipantBtn?.addEventListener('click', async () => {
    const sid = els.newParticipantId.value;
    if (!sid) return;
    try {
        await apiCall(`/projects/${state.currentDetailId}/students/${sid}`, { method: 'POST' });
        els.newParticipantId.value = '';
        renderProjectParticipants(state.currentDetailId);
    } catch (err) { alert(err.message); }
});
