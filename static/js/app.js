const API_BASE = '/api';
let currentActivityId = null;
let currentRating = 0;

document.addEventListener('DOMContentLoaded', () => {
    initNavigation();
    initActivityForm();
    initModal();
    loadActivities();
});

function initNavigation() {
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            showTab(btn.dataset.tab);
        });
    });
}

function showTab(tabId) {
    document.querySelectorAll('.tab-content').forEach(tab => tab.classList.remove('active'));
    document.getElementById(tabId).classList.add('active');
}

function initModal() {
    const modal = document.getElementById('modal');
    const closeBtn = modal.querySelector('.close');
    
    closeBtn.addEventListener('click', () => {
        modal.classList.remove('show');
    });
    
    modal.addEventListener('click', (e) => {
        if (e.target === modal) {
            modal.classList.remove('show');
        }
    });
}

function showModal(content) {
    const modal = document.getElementById('modal');
    document.getElementById('modal-body').innerHTML = content;
    modal.classList.add('show');
}

function hideModal() {
    document.getElementById('modal').classList.remove('show');
}

async function loadActivities() {
    try {
        const res = await fetch(`${API_BASE}/activities`);
        const activities = await res.json();
        renderActivities(activities);
    } catch (err) {
        console.error('Failed to load activities:', err);
    }
}

function renderActivities(activities) {
    const container = document.getElementById('activities-list');
    
    if (activities.length === 0) {
        container.innerHTML = `
            <div class="empty-state">
                <p>暂无活动，快去发布第一个活动吧！</p>
            </div>
        `;
        return;
    }
    
    container.innerHTML = activities.map(act => `
        <div class="activity-card" onclick="loadActivityDetail(${act.id})">
            <h3>${escapeHtml(act.title)}</h3>
            <div class="activity-meta">
                <span>📍 ${escapeHtml(act.location || '待定')}</span>
                <span>📅 ${formatDateTime(act.start_time)}</span>
                <span>👥 最多 ${act.max_participants} 人</span>
            </div>
            <div class="card-footer">
                <span class="status-badge status-${act.status}">${act.status === 'active' ? '进行中' : '已取消'}</span>
                <span class="fee-tag">${act.fee > 0 ? `¥${(act.fee / 100).toFixed(2)}` : '免费'}</span>
            </div>
        </div>
    `).join('');
}

function initActivityForm() {
    const form = document.getElementById('activity-form');
    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const activity = {
            title: document.getElementById('act-title').value,
            description: document.getElementById('act-description').value,
            location: document.getElementById('act-location').value,
            start_time: document.getElementById('act-start').value,
            end_time: document.getElementById('act-end').value,
            max_participants: parseInt(document.getElementById('act-max').value),
            deadline: document.getElementById('act-deadline').value,
            need_approval: document.getElementById('act-approval').checked,
            fee: parseInt(document.getElementById('act-fee').value) || 0
        };
        
        try {
            const res = await fetch(`${API_BASE}/activities`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(activity)
            });
            
            if (res.ok) {
                alert('活动发布成功！');
                form.reset();
                document.querySelector('[data-tab="activities"]').click();
                loadActivities();
            }
        } catch (err) {
            alert('发布失败，请重试');
            console.error(err);
        }
    });
}

async function loadActivityDetail(id) {
    currentActivityId = id;
    try {
        const [activityRes, registrationsRes, reviewsRes, summaryRes] = await Promise.all([
            fetch(`${API_BASE}/activities/${id}`),
            fetch(`${API_BASE}/registrations?activity_id=${id}`),
            fetch(`${API_BASE}/reviews?activity_id=${id}`),
            fetch(`${API_BASE}/activities/${id}/review-summary`)
        ]);
        
        const activity = await activityRes.json();
        const registrations = await registrationsRes.json();
        const reviews = await reviewsRes.json();
        const summary = await summaryRes.json();
        
        renderActivityDetail(activity, registrations, reviews, summary);
        showTab('activity-detail');
    } catch (err) {
        console.error('Failed to load detail:', err);
    }
}

function renderActivityDetail(activity, registrations, reviews, summary) {
    document.getElementById('detail-title').textContent = activity.title;
    
    const confirmed = registrations.filter(r => r.status === 'confirmed' && !r.is_waitlist).length;
    const waitlisted = registrations.filter(r => r.status === 'confirmed' && r.is_waitlist).length;
    
    document.getElementById('detail-content').innerHTML = `
        <div class="detail-card">
            <div class="detail-section">
                <h3>活动信息</h3>
                <div class="info-grid">
                    <div class="info-item">
                        <label>状态</label>
                        <span><span class="status-badge status-${activity.status}">${activity.status === 'active' ? '进行中' : '已取消'}</span></span>
                    </div>
                    <div class="info-item">
                        <label>地点</label>
                        <span>${escapeHtml(activity.location || '待定')}</span>
                    </div>
                    <div class="info-item">
                        <label>开始时间</label>
                        <span>${formatDateTime(activity.start_time)}</span>
                    </div>
                    <div class="info-item">
                        <label>结束时间</label>
                        <span>${formatDateTime(activity.end_time)}</span>
                    </div>
                    <div class="info-item">
                        <label>报名截止</label>
                        <span>${formatDateTime(activity.deadline)}</span>
                    </div>
                    <div class="info-item">
                        <label>最大人数</label>
                        <span>${activity.max_participants} 人</span>
                    </div>
                    <div class="info-item">
                        <label>已确认</label>
                        <span>${confirmed} 人</span>
                    </div>
                    <div class="info-item">
                        <label>等待列表</label>
                        <span>${waitlisted} 人</span>
                    </div>
                    <div class="info-item">
                        <label>费用</label>
                        <span>${activity.fee > 0 ? `¥${(activity.fee / 100).toFixed(2)}` : '免费'}</span>
                    </div>
                    <div class="info-item">
                        <label>需要审核</label>
                        <span>${activity.need_approval ? '是' : '否'}</span>
                    </div>
                </div>
                ${activity.description ? `<p style="margin-top: 16px; color: #4a5568;">${escapeHtml(activity.description)}</p>` : ''}
            </div>
            
            <div class="detail-section">
                <h3>操作</h3>
                <div class="action-buttons">
                    <button class="btn-primary" onclick="openRegisterModal()">立即报名</button>
                    ${activity.status === 'active' ? `<button class="btn-danger" onclick="cancelActivity(${activity.id})">取消活动</button>` : ''}
                    <button class="btn-secondary" onclick="generateCheckinCode(${activity.id})">生成签到码</button>
                    <button class="btn-success" onclick="openCheckinModal()">扫码签到</button>
                    <button class="btn-secondary" onclick="promoteWaitlist(${activity.id})">补位等待者</button>
                    <button class="btn-primary" onclick="openReviewModal()">评价活动</button>
                </div>
            </div>
            
            ${activity.checkin_code ? `
                <div class="checkin-display">
                    <p>当前签到码</p>
                    <div class="checkin-code">${activity.checkin_code}</div>
                </div>
            ` : ''}
            
            <div class="detail-section">
                <h3>评价汇总</h3>
                <div class="summary-box">
                    <h4>平均评分</h4>
                    <div class="value">${summary.average_rating} / 5.0</div>
                    <p style="margin-top: 8px;">共 ${summary.review_count || 0} 条评价</p>
                </div>
            </div>
            
            <div class="detail-section">
                <h3>报名列表 (${registrations.length})</h3>
                ${renderRegistrations(registrations, activity)}
            </div>
            
            <div class="detail-section">
                <h3>评价列表</h3>
                ${renderReviews(reviews)}
            </div>
        </div>
    `;
}

function renderRegistrations(regs, activity) {
    if (regs.length === 0) {
        return '<p style="color: #718096; text-align: center; padding: 20px;">暂无报名记录</p>';
    }
    
    return regs.map(reg => `
        <div class="registration-item">
            <div class="reg-info">
                <h4>${escapeHtml(reg.user_name)}</h4>
                <p>${escapeHtml(reg.phone || '未留电话')}</p>
            </div>
            <div class="reg-status">
                ${reg.is_waitlist ? `<span class="status-badge waitlist-badge">等待 #${reg.waitlist_order}</span>` : ''}
                <span class="status-badge payment-${reg.payment_status}">
                    ${reg.payment_status === 'paid' ? '已缴费' : reg.payment_status === 'refunded' ? '已退款' : '未缴费'}
                </span>
                ${reg.checked_in ? `<span class="status-badge status-active">已签到</span>` : ''}
                ${reg.status === 'pending' ? `
                    <button class="btn-success btn-small" onclick="approveRegistration(${reg.id})">通过</button>
                    <button class="btn-danger btn-small" onclick="rejectRegistration(${reg.id})">拒绝</button>
                ` : ''}
                ${reg.payment_status === 'unpaid' && reg.status === 'confirmed' ? `
                    <button class="btn-success btn-small" onclick="updatePayment(${reg.id}, 'paid')">标记已缴</button>
                ` : ''}
            </div>
        </div>
    `).join('');
}

function renderReviews(reviews) {
    if (reviews.length === 0) {
        return '<p style="color: #718096; text-align: center; padding: 20px;">暂无评价</p>';
    }
    
    return reviews.map(rev => `
        <div class="review-item">
            <div class="review-header">
                <strong>${escapeHtml(rev.user_name)}</strong>
                <span class="stars">${'★'.repeat(rev.rating)}${'☆'.repeat(5 - rev.rating)}</span>
            </div>
            ${rev.comment ? `<p style="color: #4a5568;">${escapeHtml(rev.comment)}</p>` : ''}
        </div>
    `).join('');
}

function openRegisterModal() {
    showModal(`
        <h3>活动报名</h3>
        <div class="form-group">
            <label>姓名 *</label>
            <input type="text" id="reg-name" required>
        </div>
        <div class="form-group">
            <label>电话</label>
            <input type="tel" id="reg-phone">
        </div>
        <button class="btn-primary btn-large" onclick="submitRegistration()">确认报名</button>
    `);
}

async function submitRegistration() {
    const name = document.getElementById('reg-name').value;
    const phone = document.getElementById('reg-phone').value;
    
    if (!name) {
        alert('请输入姓名');
        return;
    }
    
    try {
        const res = await fetch(`${API_BASE}/registrations`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                activity_id: currentActivityId,
                user_name: name,
                phone: phone
            })
        });
        
        if (res.ok) {
            const reg = await res.json();
            hideModal();
            if (reg.is_waitlist) {
                alert('报名成功！当前人数已满，您已进入等待列表。');
            } else if (reg.status === 'pending') {
                alert('报名成功！请等待组织者审核。');
            } else {
                alert('报名成功！');
            }
            loadActivityDetail(currentActivityId);
        } else {
            const err = await res.text();
            alert('报名失败: ' + err);
        }
    } catch (err) {
        alert('报名失败，请重试');
        console.error(err);
    }
}

async function approveRegistration(regId) {
    try {
        const res = await fetch(`${API_BASE}/registrations/${regId}/approve`, {
            method: 'POST'
        });
        if (res.ok) {
            const result = await res.json();
            alert(result.is_waitlist ? '审核通过，已加入等待列表' : '审核通过');
            loadActivityDetail(currentActivityId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

async function rejectRegistration(regId) {
    if (!confirm('确定拒绝该报名吗？')) return;
    
    try {
        const res = await fetch(`${API_BASE}/registrations/${regId}/reject`, {
            method: 'POST'
        });
        if (res.ok) {
            alert('已拒绝');
            loadActivityDetail(currentActivityId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

async function cancelActivity(actId) {
    if (!confirm('确定取消该活动吗？已缴费用户将自动标记为已退款。')) return;
    
    try {
        const res = await fetch(`${API_BASE}/activities/${actId}/cancel`, {
            method: 'POST'
        });
        if (res.ok) {
            alert('活动已取消');
            loadActivityDetail(actId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

async function generateCheckinCode(actId) {
    try {
        const res = await fetch(`${API_BASE}/activities/${actId}/checkin-code`, {
            method: 'POST'
        });
        if (res.ok) {
            const data = await res.json();
            alert(`签到码已生成：${data.code}`);
            loadActivityDetail(actId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

function openCheckinModal() {
    showModal(`
        <h3>扫码签到</h3>
        <div class="form-group">
            <label>姓名 *</label>
            <input type="text" id="checkin-name" required>
        </div>
        <div class="form-group">
            <label>签到码 *</label>
            <input type="text" id="checkin-code" required placeholder="输入6位签到码">
        </div>
        <button class="btn-primary btn-large" onclick="submitCheckin()">确认签到</button>
    `);
}

async function submitCheckin() {
    const name = document.getElementById('checkin-name').value;
    const code = document.getElementById('checkin-code').value;
    
    if (!name || !code) {
        alert('请填写完整信息');
        return;
    }
    
    try {
        const res = await fetch(`${API_BASE}/checkin`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                activity_id: currentActivityId,
                user_name: name,
                code: code
            })
        });
        
        if (res.ok) {
            hideModal();
            alert('签到成功！');
            loadActivityDetail(currentActivityId);
        } else {
            const err = await res.text();
            alert('签到失败: ' + err);
        }
    } catch (err) {
        alert('签到失败，请重试');
        console.error(err);
    }
}

async function updatePayment(regId, status) {
    try {
        const res = await fetch(`${API_BASE}/registrations/${regId}/payment`, {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ status })
        });
        if (res.ok) {
            alert('缴费状态已更新');
            loadActivityDetail(currentActivityId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

async function promoteWaitlist(actId) {
    try {
        const res = await fetch(`${API_BASE}/activities/${actId}/promote-waitlist`, {
            method: 'POST'
        });
        if (res.ok) {
            const data = await res.json();
            alert(`成功补位 ${data.promoted} 人`);
            loadActivityDetail(actId);
        }
    } catch (err) {
        alert('操作失败');
        console.error(err);
    }
}

function openReviewModal() {
    currentRating = 0;
    showModal(`
        <h3>评价活动</h3>
        <div class="form-group">
            <label>姓名 *</label>
            <input type="text" id="review-name" required>
        </div>
        <div class="form-group">
            <label>评分</label>
            <div class="rating-input">
                ${[1,2,3,4,5].map(i => `
                    <button type="button" class="star-btn" onclick="setRating(${i})" data-star="${i}">★</button>
                `).join('')}
            </div>
        </div>
        <div class="form-group">
            <label>评价内容</label>
            <textarea id="review-comment" rows="4" placeholder="分享您的参与体验..."></textarea>
        </div>
        <button class="btn-primary btn-large" onclick="submitReview()">提交评价</button>
    `);
}

function setRating(rating) {
    currentRating = rating;
    document.querySelectorAll('.star-btn').forEach((btn, idx) => {
        btn.classList.toggle('active', idx < rating);
    });
}

async function submitReview() {
    const name = document.getElementById('review-name').value;
    const comment = document.getElementById('review-comment').value;
    
    if (!name) {
        alert('请输入姓名');
        return;
    }
    if (currentRating === 0) {
        alert('请选择评分');
        return;
    }
    
    try {
        const res = await fetch(`${API_BASE}/reviews`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                activity_id: currentActivityId,
                user_name: name,
                rating: currentRating,
                comment: comment
            })
        });
        
        if (res.ok) {
            hideModal();
            alert('评价提交成功！');
            loadActivityDetail(currentActivityId);
        } else {
            const err = await res.text();
            alert('评价失败: ' + err);
        }
    } catch (err) {
        alert('评价失败，请重试');
        console.error(err);
    }
}

function formatDateTime(dt) {
    if (!dt) return '待定';
    const date = new Date(dt);
    return date.toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

function escapeHtml(str) {
    if (!str) return '';
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML;
}
