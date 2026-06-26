<template>
  <div class="app-wrapper">
    <div class="dynamic-bg">
      <div class="orb orb-1"></div>
      <div class="orb orb-2"></div>
      <div class="orb orb-3"></div>
    </div>

    <nav class="top-nav glass-panel">
      <div class="logo">
        <span class="logo-icon">💠</span> {{ globalSettings.platform_name }}
      </div>
      <div class="nav-links" v-if="currentUser">
        <span class="user-welcome">
          <span class="avatar">👤</span> 
          {{ currentUser.username }} 
          <span class="role-tag">{{ currentUser.role === 'admin' ? '管理员' : '普通用户' }}</span>
        </span>
        <button class="logout-btn-top" @click="logout">退出登录</button>
      </div>
    </nav>

    <div v-if="!currentUser" class="auth-wrapper content-layer">
      <div class="auth-box glass-card blur-heavy">
        <div class="auth-header">
          <h2>欢迎回来</h2>
          <p class="auth-subtitle">{{ isLoginMode ? `请登录${globalSettings.platform_name}` : '注册即可申请高性能计算节点' }}</p>
        </div>
        
        <div class="form-group">
          <label>账号</label><input v-model="authForm.username" placeholder="请输入用户名" class="flat-input glass-input" />
        </div>
        <div class="form-group">
          <label>密码</label><input type="password" v-model="authForm.password" placeholder="请输入密码" class="flat-input glass-input" @keyup.enter="handleAuth" />
        </div>
        
        <button class="submit-btn full-width" @click="handleAuth">{{ isLoginMode ? '登 录' : '立 即 注 册' }}</button>
        <p class="toggle-text" @click="isLoginMode = !isLoginMode">{{ isLoginMode ? '没有账号？点击注册 ➔' : '已有账号？返回登录 ➔' }}</p>
      </div>
    </div>

    <div v-if="currentUser && currentUser.role === 'user'" class="client-view content-layer">
      <div class="client-tabs">
        <button :class="['tab-btn', { active: clientTab === 'portal' }]" @click="clientTab = 'portal'">🏛️ 门户首页</button>
        <button :class="['tab-btn', { active: clientTab === 'market' }]" @click="clientTab = 'market'; fetchServers()">🛒 租赁大厅</button>
        <button :class="['tab-btn', { active: clientTab === 'my_apps' }]" @click="loadMyApps(); clientTab = 'my_apps'">📄 我的节点记录</button>
      </div>

      <div v-if="clientTab === 'portal'" class="portal-container fade-in">
        <div class="portal-hero glass-card">
          <h1>{{ globalSettings.platform_name }}</h1>
          <p class="hero-subtitle">全方位的高性能计算与大规模深度学习集群算力租赁调度管理中心</p>
          <button class="portal-cta-btn" @click="clientTab = 'market'; fetchServers()">立即进入租赁大厅 ➔</button>
        </div>

        <div class="portal-sections-grid">
          <div class="portal-info-card glass-card">
            <h3 class="card-inner-title"><span class="emoji-icon">🏢</span> 公司介绍</h3>
            <p class="multiline-text">{{ globalSettings.company_intro || '智能分布式算力集群服务商，依托自主研发的轻量化池化调度架构，致力于为高校实验室、科研机构及企业团队提供弹性裸金属资源和即开即用的高算力底座。' }}</p>
          </div>
          <div class="portal-info-card glass-card">
            <h3 class="card-inner-title"><span class="emoji-icon">⚡</span> 企业与技术优势</h3>
            <p class="multiline-text">{{ globalSettings.enterprise_desc || '平台全面部署了顶配、前沿的硬件架构与存储系统。全系节点配置超高带宽互联网络。支持在租资源独占隔离，提供全天候工单响应与实时硬件监测，全方位保障算力稳定性。' }}</p>
          </div>
        </div>

        <div class="portal-contact-banner glass-card">
          <h3 class="card-inner-title" style="margin-bottom: 12px;"><span class="emoji-icon">📞</span> 联系我们 / 服务通道</h3>
          <p class="multiline-text contact-text">{{ globalSettings.contact_info || '服务专线：025-88888888\n技术支持邮箱：support@compute-matrix.edu\n算力枢纽地址：高新校区科技创新园5号楼中心计算机房' }}</p>
        </div>
      </div>

      <div v-if="clientTab === 'market'" class="fade-in">
        <div class="card-container">
          <div class="server-card glass-card" v-for="server in servers" :key="server.id">
            <div class="card-header">{{ server.name }}</div>
            <div class="card-body">
              <div class="info-row"><span class="label">CPU</span><span class="value">{{ server.cpu }}</span></div>
              <div class="info-row" v-if="server.gpu"><span class="label">GPU</span><span class="value highlight">{{ server.gpu }}</span></div>
              <div class="info-row"><span class="label">内存</span><span class="value">{{ server.memory }}</span></div>
            </div>
            <div class="card-price">
              <span class="currency">¥</span><span class="price">{{ server.price_monthly }}</span><span class="unit">/ 月</span>
            </div>
            <button class="buy-btn" @click="openApplyModal(server)">立即申请资源</button>
          </div>
          <div v-if="servers.length === 0" class="empty-state" style="width:100%">暂无可用算力节点</div>
        </div>
      </div>

      <div v-if="clientTab === 'my_apps'" class="my-apps-container fade-in">
        <div class="app-list">
          <div v-for="app in myApplications" :key="app.id" class="my-app-card glass-card">
            <div class="app-head">
              <h3 class="app-title">📦 {{ app.server_name || '已下架的节点' }}</h3>
              <span :class="['status-badge', app.status.toLowerCase()]">{{ app.status }}</span>
            </div>
            <div class="app-details">
              <span><strong>申请人:</strong> {{ app.customer_name }}</span>
              <span><strong>时长:</strong> {{ app.duration_months }} 个月</span>
            </div>
            <div v-if="app.status === 'Approved' && app.assigned_info" class="success-info glass-input">
              <div class="success-title">🎉 节点分配信息 (请妥善保管)</div><pre>{{ app.assigned_info }}</pre>
            </div>
          </div>
          <div v-if="myApplications.length === 0" class="empty-state"><span class="empty-icon">📭</span><p>暂无申请记录</p></div>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay">
        <div class="modal-content glass-card blur-heavy">
          <h3 class="modal-title">节点资源申请</h3>
          <div class="selected-info"><span class="info-icon">💡</span> 您正在申请：<strong>{{ selectedServer?.name }}</strong></div>
          <div class="form-group"><label>真实姓名/团队</label><input v-model="form.customer_name" class="flat-input glass-input" /></div>
          <div class="form-group"><label>联系方式</label><input v-model="form.contact" class="flat-input glass-input" /></div>
          <div class="form-group"><label>申请时长 (月)</label><input type="number" v-model="form.duration_months" min="1" class="flat-input glass-input" /></div>
          <div class="form-group"><label>用途说明 (研究方向/环境需求)</label><textarea v-model="form.usage_desc" class="flat-input glass-input"></textarea></div>
          <div class="modal-actions"><button class="cancel-btn" @click="showModal = false">取消</button><button class="submit-btn" @click="submitApply">提交申请单</button></div>
        </div>
      </div>
    </Teleport>

    <div v-if="currentUser && currentUser.role === 'admin'" class="admin-dashboard-layout content-layer">
      <aside class="admin-sidebar">
        <ul class="admin-menu">
          <li :class="{ active: adminTab === 'dashboard' }" @click="switchAdminTab('dashboard')"><span class="menu-icon">📊</span> 数据看板</li>
          <li :class="{ active: adminTab === 'applications' }" @click="switchAdminTab('applications')"><span class="menu-icon">📋</span> 工单审批</li>
          <li :class="{ active: adminTab === 'products' }" @click="switchAdminTab('products')"><span class="menu-icon">📦</span> 节点商品管理</li>
          <li :class="{ active: adminTab === 'settings' }" @click="switchAdminTab('settings')"><span class="menu-icon">⚙️</span> 平台客制化</li>
        </ul>
      </aside>
      
      <main class="admin-content">
        <div v-if="adminTab === 'dashboard'" class="dashboard-tab fade-in">
          <h2 class="page-title">平台运营概览</h2>
          <div class="stats-grid">
            <div class="stat-card total glass-card">
              <div class="stat-title">总计工单</div><div class="stat-value">{{ stats.total }}</div>
            </div>
            <div class="stat-card pending glass-card">
              <div class="stat-title">待审批</div><div class="stat-value">{{ stats.pending }}</div>
            </div>
            <div class="stat-card approved glass-card">
              <div class="stat-title">已交付节点</div><div class="stat-value">{{ stats.approved }}</div>
            </div>
          </div>
        </div>

        <div v-if="adminTab === 'applications'" class="apps-tab fade-in">
          <h2 class="page-title">资源调度与审批中心</h2>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>申请方</th><th>需求机型</th><th>周期</th><th>当前状态</th><th>操作调度</th></tr></thead>
              <tbody>
                <tr v-for="app in allApplications" :key="app.id">
                  <td><div class="user-name">{{ app.customer_name }}</div><div class="user-contact">{{ app.contact }}</div></td>
                  <td class="bold-text">{{ app.server_name || '已下架节点' }}</td>
                  <td>{{ app.duration_months }} 个月</td>
                  <td><span :class="['status-badge', app.status.toLowerCase()]">{{ app.status }}</span></td>
                  <td class="action-cell">
                    <div v-if="app.status === 'Pending'" class="action-form">
                      <textarea v-model="app.temp_info" placeholder="输入分配的IP、账号和初始化密码..." class="flat-input small-input glass-input"></textarea>
                      <div class="action-buttons">
                        <button class="btn-pass" @click="approveApp(app.id, app.temp_info)">开通交付</button>
                        <button class="btn-reject" @click="rejectApp(app.id)">驳回</button>
                        <button class="btn-delete" @click="deleteApp(app.id)">删除</button>
                      </div>
                    </div>
                    <div v-else class="action-finished">
                      <span class="finished-text">✅ 已归档</span>
                      <button class="btn-delete" @click="deleteApp(app.id)">清理旧工单</button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-if="adminTab === 'products'" class="add-product-tab fade-in">
          <div class="flex-header"><h2 class="page-title">算力节点库管理</h2><button class="submit-btn" @click="openServerModal(null)">+ 发布新节点</button></div>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>商品名称</th><th>核心配置 (CPU/GPU)</th><th>价格</th><th>操作</th></tr></thead>
              <tbody>
                <tr v-for="server in servers" :key="server.id">
                  <td class="bold-text">{{ server.name }}</td>
                  <td><div style="font-size: 13px; color: #4b5563;">{{ server.cpu }}</div><div style="font-size: 13px; color: #4f46e5; font-weight: bold;" v-if="server.gpu">{{ server.gpu }}</div></td>
                  <td style="color: #111827; font-weight: bold;">¥ {{ server.price_monthly }}/月</td>
                  <td><button class="btn-edit" @click="openServerModal(server)">编辑</button><button class="btn-reject" style="margin-left:8px;" @click="deleteServer(server.id, server.name)">下架</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-if="adminTab === 'settings'" class="settings-tab fade-in">
          <h2 class="page-title">平台客制化与安全设置</h2>
          <div class="form-row">
            <div class="form-card half glass-card" style="max-height: 80vh; overflow-y: auto;">
              <h3 style="margin-top:0; border-bottom: 1px solid rgba(0,0,0,0.05); padding-bottom: 15px; color: #374151;">🎨 平台与门户信息定制</h3>
              <div class="form-group"><label>系统显示名称 (Logo文案)</label><input v-model="editSettings.platform_name" class="flat-input glass-input" /></div>
              <div class="form-group"><label>底部公司版权声明 (Trademark)</label><input v-model="editSettings.copyright" class="flat-input glass-input" /></div>
              
              <div class="form-group"><label>官网门户：公司介绍文案</label><textarea v-model="editSettings.company_intro" rows="4" placeholder="未填则显示极客默认占位文案..." class="flat-input glass-input"></textarea></div>
              <div class="form-group"><label>官网门户：企业与技术优势文案</label><textarea v-model="editSettings.enterprise_desc" rows="4" placeholder="未填则显示极客默认占位文案..." class="flat-input glass-input"></textarea></div>
              <div class="form-group"><label>官网门户：联系方式与通道</label><textarea v-model="editSettings.contact_info" rows="3" placeholder="未填则显示极客默认占位文案..." class="flat-input glass-input"></textarea></div>
              
              <div style="text-align: right; margin-top: 20px;"><button class="submit-btn" @click="saveSettings">保存并发布配置</button></div>
            </div>

            <div class="form-card half glass-card">
              <h3 style="margin-top:0; border-bottom: 1px solid rgba(0,0,0,0.05); padding-bottom: 15px; color: #374151;">🔒 账号安全管理</h3>
              <div class="form-group"><label>原管理员密码</label><input type="password" v-model="pwdForm.old_password" class="flat-input glass-input" /></div>
              <div class="form-group"><label>新密码</label><input type="password" v-model="pwdForm.new_password" class="flat-input glass-input" /></div>
              <div class="form-group"><label>确认新密码</label><input type="password" v-model="pwdForm.confirm_password" class="flat-input glass-input" /></div>
              <div style="text-align: right; margin-top: 20px;"><button class="btn-reject" @click="changePassword" style="padding: 12px 24px; width: auto;">立即修改密码</button></div>
            </div>
          </div>
        </div>

      </main>
    </div>
    
    <Teleport to="body">
      <div v-if="showServerAdminModal" class="modal-overlay">
        <div class="modal-content glass-card blur-heavy" style="max-width: 600px;">
          <h3 class="modal-title">{{ isEditingServer ? '编辑节点配置' : '发布新算力节点' }}</h3>
          <div class="form-group"><label>商品名称</label><input v-model="newServer.name" class="flat-input glass-input" /></div>
          <div class="form-row">
            <div class="form-group half"><label>CPU 配置</label><input v-model="newServer.cpu" class="flat-input glass-input" /></div>
            <div class="form-group half"><label>GPU 配置 (可选)</label><input v-model="newServer.gpu" class="flat-input glass-input" /></div>
          </div>
          <div class="form-row">
            <div class="form-group half"><label>系统内存</label><input v-model="newServer.memory" class="flat-input glass-input" /></div>
            <div class="form-group half"><label>网络带宽</label><input v-model="newServer.bandwidth" class="flat-input glass-input" /></div>
          </div>
          <div class="form-row">
            <div class="form-group half"><label>防御能力</label><input v-model="newServer.defense" class="flat-input glass-input" /></div>
            <div class="form-group half"><label>月付价格 (¥)</label><input type="number" v-model="newServer.price_monthly" class="flat-input glass-input" /></div>
          </div>
          <div class="modal-actions"><button class="cancel-btn" @click="showServerAdminModal = false">取消</button><button class="submit-btn" @click="saveServer">{{ isEditingServer ? '保存修改' : '确认发布' }}</button></div>
        </div>
      </div>
    </Teleport>

    <footer class="app-footer glass-panel-bottom" v-if="globalSettings.copyright">
      {{ globalSettings.copyright }}
    </footer>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const apiBase = `http://${window.location.hostname}:8000`

const currentUser = ref(null)
const isLoginMode = ref(true)
const authForm = ref({ username: '', password: '' })
const clientTab = ref('portal') 

const servers = ref([])
const myApplications = ref([])
const showModal = ref(false)
const selectedServer = ref(null)
const form = ref({ customer_name: '', contact: '', usage_desc: '', duration_months: 1 })
const adminTab = ref('dashboard')
const stats = ref({ total: 0, pending: 0, approved: 0 })
const allApplications = ref([])

const showServerAdminModal = ref(false)
const isEditingServer = ref(false)
const editingServerId = ref(null)
const newServer = ref({ name: '', cpu: '', gpu: '', memory: '', bandwidth: '', defense: '', price_monthly: '' })

const globalSettings = ref({ platform_name: '算力平台租赁系统', copyright: '', bg_image: '', company_intro: '', enterprise_desc: '', contact_info: '' })
const editSettings = ref({ platform_name: '', copyright: '', bg_image: '', company_intro: '', enterprise_desc: '', contact_info: '' })
const pwdForm = ref({ old_password: '', new_password: '', confirm_password: '' })

const fetchGlobalSettings = async () => {
  try {
    const res = await fetch(`${apiBase}/api/settings`)
    const data = await res.json()
    globalSettings.value = data
    editSettings.value = { ...data }
  } catch (e) { console.error("读取全局配置失败") }
}

const handleAuth = async () => {
  // 👑 修复 Bug 1: 增加空账号密码校验
  if (!authForm.value.username.trim() || !authForm.value.password.trim()) {
    return alert("账号和密码不能为空！")
  }

  const endpoint = isLoginMode.value ? '/api/login' : '/api/register'
  try {
    const res = await fetch(`${apiBase}${endpoint}`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(authForm.value)
    })
    const data = await res.json()
    if (res.ok) {
      if (isLoginMode.value) {
        currentUser.value = data.user
        if(currentUser.value.role === 'admin') {
          switchAdminTab('dashboard')
        } else {
          clientTab.value = 'portal' 
          fetchServers()
        }
      } else {
        alert("注册成功，请登录！")
        isLoginMode.value = true
        authForm.value.password = ''
      }
    } else { alert(data.detail) }
  } catch (e) { alert("网络错误") }
}

const logout = () => { currentUser.value = null; authForm.value = {username:'', password:''} }
const fetchServers = async () => { const res = await fetch(`${apiBase}/api/servers`); servers.value = await res.json() }
const loadMyApps = async () => { const res = await fetch(`${apiBase}/api/user/${currentUser.value.id}/applications`); myApplications.value = await res.json() }
const openApplyModal = (server) => { selectedServer.value = server; showModal.value = true }
const submitApply = async () => {
  await fetch(`${apiBase}/api/applications`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ server_id: selectedServer.value.id, user_id: currentUser.value.id, ...form.value })
  })
  alert('申请成功！'); showModal.value = false; loadMyApps(); clientTab.value = 'my_apps'
}

const switchAdminTab = (tab) => {
  adminTab.value = tab; 
  if(tab === 'dashboard' || tab === 'applications') loadAdminData()
  else if(tab === 'products') fetchServers()
}

const loadAdminData = async () => {
  const resStats = await fetch(`${apiBase}/api/admin/stats`); stats.value = await resStats.json()
  const resApps = await fetch(`${apiBase}/api/admin/applications`); allApplications.value = await resApps.json()
}
const approveApp = async (id, info) => {
  if(!info) return alert("请填写分配给客户的节点信息！")
  await fetch(`${apiBase}/api/admin/applications/${id}`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status: 'Approved', assigned_info: info })
  })
  loadAdminData()
}
const rejectApp = async (id) => {
  await fetch(`${apiBase}/api/admin/applications/${id}`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ status: 'Rejected', assigned_info: '' })
  })
  loadAdminData()
}

const deleteApp = async (id) => {
  if (!confirm('⚠️ 确定要彻底删除这条工单记录吗？')) return
  await fetch(`${apiBase}/api/admin/applications/${id}`, { method: 'DELETE' })
  loadAdminData()
}

const openServerModal = (server) => {
  if (server) { isEditingServer.value = true; editingServerId.value = server.id; newServer.value = { ...server } } 
  else { isEditingServer.value = false; editingServerId.value = null; newServer.value = { name: '', cpu: '', gpu: '', memory: '', bandwidth: '', defense: '', price_monthly: '' } }
  showServerAdminModal.value = true
}

const saveServer = async () => {
  if (!newServer.value.name || !newServer.value.price_monthly) return alert('商品名称和月付价格必填！')
  const endpoint = isEditingServer.value ? `/api/admin/servers/${editingServerId.value}` : `/api/admin/servers`
  const method = isEditingServer.value ? 'PUT' : 'POST'
  await fetch(`${apiBase}${endpoint}`, {
    method: method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newServer.value)
  })
  alert(isEditingServer.value ? '商品修改成功！' : '商品上架成功！')
  showServerAdminModal.value = false
  fetchServers()
}
const deleteServer = async (id, name) => {
  if (!confirm(`确定要下架并删除 [${name}] 吗？`)) return
  await fetch(`${apiBase}/api/admin/servers/${id}`, { method: 'DELETE' })
  alert('商品已下架')
  fetchServers()
}

const saveSettings = async () => {
  await fetch(`${apiBase}/api/admin/settings`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(editSettings.value)
  })
  alert('平台定制及门户信息已全面同步！')
  fetchGlobalSettings() 
}

const changePassword = async () => {
  if (pwdForm.value.new_password !== pwdForm.value.confirm_password) return alert('两次输入的新密码不一致！')
  if (pwdForm.value.new_password.length < 6) return alert('新密码长度不能少于6位！')
  
  const res = await fetch(`${apiBase}/api/admin/password`, {
    method: 'PUT', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ user_id: currentUser.value.id, old_password: pwdForm.value.old_password, new_password: pwdForm.value.new_password })
  })
  const data = await res.json()
  if(res.ok) {
    alert(data.message); logout(); pwdForm.value = { old_password: '', new_password: '', confirm_password: '' }
  } else { alert(data.detail) }
}

onMounted(() => { 
  fetchGlobalSettings(); 
  if(currentUser.value && currentUser.value.role === 'user') fetchServers() 
})
</script>

<style scoped>
/* ================= 全局 & 变量 ================= */
.app-wrapper { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; min-height: 100vh; color: #1f2937; display: flex; flex-direction: column; position: relative;}
.flat-input { font-family: inherit; }
.fade-in { animation: fadeIn 0.4s ease-in-out; }
@keyframes fadeIn { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: translateY(0); } }
.flex-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px;}
.content-layer { position: relative; z-index: 10; }

/* ================= 柔和留白流体背景 ================= */
.dynamic-bg { position: fixed; top: 0; left: 0; width: 100vw; height: 100vh; overflow: hidden; z-index: 0; background: #f8fafc; }
.orb { position: absolute; border-radius: 50%; filter: blur(100px); opacity: 0.5; animation: float 15s infinite ease-in-out alternate; }
.orb-1 { width: 50vw; height: 50vw; background: rgba(129, 140, 248, 0.4); top: -10%; left: -5%; }
.orb-2 { width: 60vw; height: 60vw; background: rgba(192, 38, 211, 0.25); bottom: -15%; right: -10%; animation-delay: -3s;}
.orb-3 { width: 40vw; height: 40vw; background: rgba(59, 130, 246, 0.35); top: 35%; left: 35%; animation-delay: -7s;}

@keyframes float { 0% { transform: translate(0, 0) scale(1); } 100% { transform: translate(3%, 5%) scale(1.1); } }

/* ================= 高级毛玻璃体系 ================= */
.glass-panel { background: rgba(255, 255, 255, 0.7); backdrop-filter: blur(24px); -webkit-backdrop-filter: blur(24px); border-bottom: 1px solid rgba(255, 255, 255, 0.5); box-shadow: 0 4px 30px rgba(0, 0, 0, 0.03); }
.glass-panel-bottom { background: rgba(255, 255, 255, 0.6); backdrop-filter: blur(20px); border-top: 1px solid rgba(255, 255, 255, 0.4); margin-top: auto;}
.glass-card { background: rgba(255, 255, 255, 0.8); backdrop-filter: blur(16px); border: 1px solid rgba(255, 255, 255, 0.8); box-shadow: 0 8px 32px rgba(0, 0, 0, 0.04); }
.glass-input { background: rgba(255, 255, 255, 0.6) !important; border: 1px solid rgba(255, 255, 255, 0.8) !important; }
.glass-input:focus { background: rgba(255, 255, 255, 0.95) !important; border-color: #4f46e5 !important;}
.blur-heavy { background: #ffffff; /* 兜底纯白防止部分浏览器失效 */ background: rgba(255, 255, 255, 0.9); backdrop-filter: blur(30px); }

/* ================= 顶部导航 ================= */
.top-nav { display: flex; justify-content: space-between; padding: 0 40px; height: 64px; align-items: center; position: sticky; top: 0; z-index: 100;}
.logo { font-size: 20px; font-weight: 800; color: #111827; display: flex; align-items: center; gap: 8px; letter-spacing: 0.5px;}
.logo-icon { font-size: 24px; color: #4f46e5; }
.nav-links { display: flex; align-items: center; gap: 20px; }
.user-welcome { font-size: 14px; font-weight: 600; color: #374151; display: flex; align-items: center; gap: 8px;}
.role-tag { background: rgba(224, 231, 255, 0.8); color: #4338ca; padding: 2px 8px; border-radius: 12px; font-size: 12px; font-weight: bold;}
.logout-btn-top { background: rgba(255,255,255,0.7); color: #4b5563; border: 1px solid rgba(255,255,255,0.9); padding: 8px 16px; border-radius: 8px; font-weight: 600; cursor: pointer; transition: all 0.2s; white-space: nowrap;}
.logout-btn-top:hover { background: #fff; color: #111827; }

/* ================= 登录视图 ================= */
.auth-wrapper { flex-grow: 1; display: flex; justify-content: center; align-items: center;}
.auth-box { padding: 40px; border-radius: 24px; width: 100%; max-width: 400px; }
.auth-header { text-align: center; margin-bottom: 30px; }
.auth-header h2 { margin: 0 0 8px 0; font-size: 26px; color: #111827; font-weight: 800;}
.auth-subtitle { margin: 0; color: #4b5563; font-size: 14px; font-weight: 500;}
.toggle-text { text-align: center; color: #4f46e5; cursor: pointer; margin-top: 20px; font-size: 14px; font-weight: 700;}

/* ================= 官网门户界面模块样式 ================= */
.portal-container { max-width: 1000px; margin: 0 auto; padding: 20px 40px 60px 40px; display: flex; flex-direction: column; gap: 30px; }
.portal-hero { padding: 50px; border-radius: 24px; text-align: center; background: linear-gradient(135deg, rgba(255,255,255,0.9) 0%, rgba(238,242,255,0.8) 100%); border: 1px solid rgba(255,255,255,0.9); }
.portal-hero h1 { font-size: 38px; font-weight: 900; color: #111827; margin: 0 0 16px 0; letter-spacing: 1px; background: linear-gradient(to right, #111827, #4f46e5); -webkit-background-clip: text; -webkit-text-fill-color: transparent;}
.hero-subtitle { font-size: 16px; color: #4b5563; margin: 0 auto 30px auto; max-width: 600px; line-height: 1.6; font-weight: 500; }
.portal-cta-btn { background: #4f46e5; color: white; border: none; padding: 14px 36px; border-radius: 14px; font-size: 16px; font-weight: 700; cursor: pointer; transition: all 0.3s; box-shadow: 0 8px 20px rgba(79, 70, 229, 0.3); }
.portal-cta-btn:hover { background: #4338ca; transform: translateY(-3px); box-shadow: 0 12px 24px rgba(79, 70, 229, 0.45); }
.portal-sections-grid { display: flex; gap: 24px; }
.portal-info-card { flex: 1; padding: 30px; border-radius: 20px; }
.card-inner-title { margin: 0 0 16px 0; font-size: 18px; font-weight: 800; color: #111827; display: flex; align-items: center; gap: 8px; }
.emoji-icon { font-size: 20px; }
.multiline-text { font-size: 14px; color: #4b5563; line-height: 1.7; margin: 0; white-space: pre-wrap; font-weight: 500; }
.portal-contact-banner { padding: 30px; border-radius: 20px; }
.contact-text { font-size: 15px; color: #374151; background: rgba(255,255,255,0.4); padding: 16px; border-radius: 12px; border: 1px solid rgba(255,255,255,0.6); }

/* ================= 客户端大厅 ================= */
.client-view { flex-grow: 1; }
.client-tabs { display: flex; justify-content: center; gap: 16px; padding: 30px 0;}
.tab-btn { background: rgba(255,255,255,0.5); backdrop-filter: blur(10px); padding: 12px 28px; border: 1px solid rgba(255,255,255,0.6); color: #4b5563; font-weight: 700; border-radius: 12px; cursor: pointer; transition: 0.3s;}
.tab-btn:hover { background: rgba(255,255,255,0.8); }
.tab-btn.active { background: rgba(255,255,255,0.95); color: #4f46e5; border-color: white; box-shadow: 0 4px 12px rgba(0,0,0,0.05); }

.card-container { display: flex; flex-wrap: wrap; justify-content: center; gap: 24px; padding: 0 40px 60px 40px;}
.server-card { border-radius: 20px; width: 320px; padding: 28px; transition: 0.4s;}
.server-card:hover { transform: translateY(-8px); box-shadow: 0 15px 30px rgba(0,0,0,0.08); background: rgba(255,255,255,0.95);}
.card-header { font-size: 20px; font-weight: 800; margin-bottom: 24px;}
.info-row { display: flex; justify-content: space-between; margin-bottom: 14px; font-size: 14px;}
.info-row .label { color: #6b7280; font-weight: 500;} .info-row .value { font-weight: 600; }
.highlight { color: #4f46e5; font-weight: 800; background: rgba(79, 70, 229, 0.1); padding: 4px 8px; border-radius: 6px;}
.card-price { margin: 24px 0; padding-top: 24px; border-top: 1px dashed rgba(0,0,0,0.1);}
.card-price .currency { font-size: 18px; font-weight: bold; color: #4f46e5;}
.card-price .price { font-size: 36px; font-weight: 900; margin: 0 6px;}
.buy-btn { width: 100%; background: rgba(255,255,255,0.6); color: #4f46e5; border: 1px solid rgba(79, 70, 229, 0.2); padding: 14px; border-radius: 12px; font-weight: 700; cursor: pointer; transition: 0.3s;}
.buy-btn:hover { background: #4f46e5; color: white; border-color: #4f46e5;}

/* ================= 弹窗底层修正体系 (坚如磐石) ================= */
.modal-overlay { 
  position: fixed; top: 0; left: 0; right: 0; bottom: 0; 
  width: 100vw; height: 100vh; 
  background: rgba(17, 24, 39, 0.4); 
  display: flex; justify-content: center; align-items: center; 
  z-index: 9999; 
}
.modal-content { 
  padding: 36px; border-radius: 24px; width: 90%; max-width: 480px; 
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
}
.modal-title { margin: 0 0 24px 0; font-size: 22px; font-weight: 800;}
.selected-info { background: rgba(79, 70, 229, 0.1); border-radius: 12px; padding: 14px; margin-bottom: 24px; color: #4338ca; font-weight: 600;}
.modal-actions { display: flex; gap: 12px; margin-top: 30px; justify-content: flex-end;}

/* ================= 基础组件 ================= */
.form-group { margin-bottom: 20px; }
.form-group label { display: block; margin-bottom: 8px; font-size: 14px; font-weight: 600; color: #374151;}
.flat-input { width: 100%; padding: 14px 16px; border-radius: 12px; box-sizing: border-box; font-size: 14px; transition: all 0.2s; outline: none; border: 1px solid #d1d5db; background-color: #f9fafb;}
.submit-btn { background: #4f46e5; color: white; border: none; padding: 14px 24px; border-radius: 12px; font-weight: 700; cursor: pointer; transition: all 0.2s; box-shadow: 0 4px 12px rgba(79, 70, 229, 0.25);}
.submit-btn:hover { background: #4338ca; transform: translateY(-2px); box-shadow: 0 6px 16px rgba(79, 70, 229, 0.4); }
.cancel-btn { background: rgba(255,255,255,0.6); color: #4b5563; border: 1px solid rgba(255,255,255,0.9); padding: 12px 24px; border-radius: 12px; font-weight: 600; cursor: pointer;}
.full-width { width: 100%; }
.form-row { display: flex; gap: 20px; }
.form-row .half { flex: 1; }
.form-card { padding: 32px; border-radius: 20px;}

/* ================= 后台框架 ================= */
.admin-dashboard-layout { display: flex; flex-grow: 1; }
.admin-sidebar { width: 240px; padding: 24px 0; background: transparent; }
.admin-menu { list-style: none; padding: 0; margin: 0;}
.admin-menu li { margin: 8px 16px; padding: 12px 20px; border-radius: 12px; cursor: pointer; color: #4b5563; font-weight: 600; display: flex; align-items: center; gap: 12px; transition: 0.3s;}
.admin-menu li:hover { background: rgba(255,255,255,0.6); transform: translateX(4px); }
.admin-menu li.active { background: rgba(255,255,255,0.95); color: #4f46e5; box-shadow: 0 4px 12px rgba(0,0,0,0.04); }
.admin-content { flex-grow: 1; padding: 40px; overflow-y: auto;}
.page-title { margin: 0 0 24px 0; font-size: 26px; color: #111827; font-weight: 800;}

.stats-grid { display: flex; gap: 24px; margin-bottom: 30px;}
.stat-card { flex: 1; padding: 28px; border-radius: 20px; transition: transform 0.3s;}
.stat-card:hover { transform: translateY(-4px); }
.stat-title { font-size: 16px; font-weight: 600; color: #6b7280; margin-bottom: 12px; }
.stat-value { font-size: 46px; font-weight: 900; }
.stat-card.total .stat-value { color: #3b82f6; }
.stat-card.pending .stat-value { color: #f59e0b; }
.stat-card.approved .stat-value { color: #10b981; }

.table-container { border-radius: 20px; overflow: hidden; padding: 10px;}
.data-table { width: 100%; border-collapse: collapse; text-align: left;}
.data-table th, .data-table td { padding: 18px 24px; border-bottom: 1px solid rgba(0,0,0,0.04); background: transparent;}
.data-table th { color: #4b5563; font-weight: 700; font-size: 14px;}
.bold-text { font-weight: 700; color: #111827;}
.status-badge { padding: 6px 14px; border-radius: 999px; font-size: 12px; font-weight: 700;}
.status-badge.pending { background: rgba(245, 158, 11, 0.12); color: #b45309; }
.status-badge.approved { background: rgba(16, 185, 129, 0.12); color: #047857; }
.status-badge.rejected { background: rgba(239, 68, 68, 0.12); color: #b91c1c; }

.btn-edit { background: rgba(255,255,255,0.6); color: #4f46e5; border: 1px solid rgba(79, 70, 229, 0.3); padding: 8px 16px; border-radius: 8px; cursor: pointer; font-weight: 600;}
.btn-pass { background: #10b981; color: white; border: none; padding: 8px 16px; border-radius: 8px; cursor: pointer; font-weight: 600; border: 1px solid #10b981;}
.btn-reject { background: rgba(239, 68, 68, 0.1); color: #ef4444; border: 1px solid rgba(239, 68, 68, 0.15); padding: 8px 16px; border-radius: 8px; cursor: pointer; font-weight: 600;}
.btn-delete { background: rgba(239, 68, 68, 0.08); color: #ef4444; border: 1px solid rgba(239, 68, 68, 0.15); padding: 8px 16px; border-radius: 8px; cursor: pointer; font-weight: 600; transition: all 0.2s; margin-left: 6px;}
.btn-delete:hover { background: #ef4444; color: white; box-shadow: 0 4px 12px rgba(239, 68, 68, 0.25); border-color: #ef4444;}
.action-finished { display: flex; align-items: center; gap: 12px;}
.finished-text { font-size: 13px; color: #6b7280; font-weight: 600; }
.action-form { display: flex; flex-direction: column; gap: 8px;}
.small-input { padding: 8px 12px; height: 60px; font-size: 12px; resize: vertical;}
.action-buttons { display: flex; gap: 4px;}

/* ================= 底部及额外 ================= */
.app-footer { text-align: center; padding: 20px; font-size: 13px; color: #6b7280; font-weight: 500; margin-top: auto;}
.my-apps-container { padding: 0 20px; max-width: 800px; margin: 0 auto;}
.my-app-card { padding: 28px; border-radius: 20px; margin-bottom: 20px;}
.app-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px;}
.success-info { padding: 18px; border-radius: 12px; border: 1px solid rgba(16, 185, 129, 0.2); margin-top: 16px;}
.empty-state { text-align: center; padding: 60px 0; color: #6b7280; font-size: 16px; font-weight: 600;}
</style>
