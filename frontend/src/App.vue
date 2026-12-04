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
    <div v-if="(error || notice) && !showModal && !showServerAdminModal" :class="['message', { 'message-error': error }]" :role="error ? 'alert' : 'status'">{{ error || notice }}</div>

    <div v-if="!currentUser" class="auth-wrapper content-layer">
      <div class="auth-box glass-card blur-heavy">
        <div class="auth-header">
          <h2>{{ isLoginMode ? "欢迎回来" : "创建账号" }}</h2>
          <p class="auth-subtitle">{{ isLoginMode ? `请登录${globalSettings.platform_name}` : '注册即可申请高性能计算节点' }}</p>
        </div>
        
        <div class="form-group">
          <label>账号</label><input v-model="authForm.username" placeholder="请输入用户名" class="flat-input glass-input" />
        </div>
        <div class="form-group">
          <label>密码</label><input type="password" v-model="authForm.password" placeholder="请输入密码" class="flat-input glass-input" @keyup.enter="handleAuth" />
        </div>
        
        <button class="submit-btn full-width" @click="handleAuth">{{ isLoginMode ? '登 录' : '立 即 注 册' }}</button>
        <button type="button" class="toggle-text" @click="isLoginMode = !isLoginMode; error = ''">{{ isLoginMode ? '没有账号？点击注册 ➔' : '已有账号？返回登录 ➔' }}</button>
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
            <p class="multiline-text">{{ globalSettings.company_intro || '在租赁大厅查看各机型规格、库存与月付参考价。' }}</p>
          </div>
          <div class="portal-info-card glass-card">
            <h3 class="card-inner-title"><span class="emoji-icon">⚡</span> 企业与技术优势</h3>
            <p class="multiline-text">{{ globalSettings.enterprise_desc || '提交申请后可在「我的节点记录」跟进审批和交付。' }}</p>
          </div>
        </div>

        <div class="portal-contact-banner glass-card">
          <h3 class="card-inner-title" style="margin-bottom: 12px;"><span class="emoji-icon">📞</span> 联系我们 / 服务通道</h3>
          <p class="multiline-text contact-text">{{ globalSettings.contact_info || '请联系部署本平台的管理员。' }}</p>
        </div>
      </div>

      <section v-if="clientTab === 'market'" class="market-shell fade-in">
        <header class="market-hero">
          <div><div class="market-eyebrow">RESOURCE CATALOG / 01</div><h1>算力租赁市场</h1><p>按任务挑选 GPU 或 CPU 节点，先比较配置与报价，再提交租赁申请。</p></div>
          <div class="market-kpis"><div><strong>{{ servers.length }}</strong><span>上架机型</span></div><div><strong>{{ availableModels }}</strong><span>当前可交付</span></div></div>
        </header>
        <div class="market-layout">
          <aside class="market-filter" aria-label="筛选节点">
            <div class="market-heading"><h2>筛选节点</h2><button type="button" @click="resetCatalog">重置</button></div>
            <label>搜索规格<input v-model="catalog.query" placeholder="如 A100、南京、EPYC"></label>
            <label>节点类型<select aria-label="节点类型" v-model="catalog.kind"><option value="">全部类型</option><option value="gpu">GPU 节点</option><option value="cpu">CPU 节点</option></select></label>
            <label>机房地区<select aria-label="机房地区" v-model="catalog.region"><option value="">全部地区</option><option v-for="region in regions" :key="region" :value="region">{{ region }}</option></select></label>
            <label>单卡显存 ≥ GB<input v-model.number="catalog.minVram" type="number" min="0" inputmode="numeric" placeholder="不限" aria-label="最低单卡显存"></label>
            <label>月预算 ≤ ¥<input v-model.number="catalog.maxPrice" type="number" min="0" step="0.01" inputmode="decimal" placeholder="不限" aria-label="最高月预算"></label>
            <label class="market-checkbox"><input v-model="catalog.available" type="checkbox"> 仅看可交付</label>
          </aside>
          <div class="market-results">
            <div class="market-result-head"><h2>可租机型 <span aria-live="polite">{{ filteredServers.length }} 项结果</span></h2>
              <label>排序 <select aria-label="排序" v-model="catalog.sort"><option value="recommended">可交付优先</option><option value="price_asc">月价从低到高</option><option value="price_desc">月价从高到低</option><option value="vram">单卡显存从高到低</option></select></label>
            </div>
            <article v-for="server in filteredServers" :key="server.id" class="market-card">
              <div class="market-card-heading">
                <div><div class="machine-tags"><span>{{ server.gpu?.trim() ? 'GPU 节点' : 'CPU 节点' }}</span><span>{{ server.region || '机房未标注' }}</span></div><h3>{{ server.name }}</h3><p>{{ gpuLabel(server) }}</p></div>
                <span :class="['stock-pill', { 'stock-wait': !server.available }]">{{ server.available ? '可交付 ' + server.available + ' 台' : '候补' }}</span>
              </div>
              <dl class="machine-specs"><div><dt>单卡显存</dt><dd>{{ vramLabel(server) }}</dd></div><div><dt>CPU</dt><dd>{{ server.cpu }}</dd></div><div><dt>内存</dt><dd>{{ server.memory }}</dd></div><div><dt>存储</dt><dd>{{ server.storage || '待确认' }}</dd></div><div><dt>带宽</dt><dd>{{ server.bandwidth }}</dd></div></dl>
              <div class="market-card-footer"><div class="market-price"><strong>¥{{ server.price_monthly }}</strong><span> / 台 / 月</span></div><div class="market-actions">
                <button type="button" :aria-pressed="chosen.includes(server.id)" @click="toggleCompare(server.id)" :disabled="!chosen.includes(server.id) && chosen.length >= 3">{{ chosen.includes(server.id) ? '已加入对比' : '加入对比' }}</button>
                <button type="button" @click="detail = server">查看配置</button>
                <button type="button" class="market-primary" @click="openApplyModal(server)">{{ server.available > 0 ? '立即申请资源' : '提交候补申请' }}</button>
              </div></div>
            </article>
            <div v-if="!filteredServers.length" class="market-empty"><strong>没有匹配机型</strong><p>可以调整显存、预算或地区，也可以清空全部条件。</p><button type="button" @click="resetCatalog">清空筛选</button></div>
          </div>
        </div>

        <div v-if="chosenServers.length" class="compare-tray" aria-label="已选机型">
          <div><strong>已选 {{ chosenServers.length }} / 3</strong><span v-for="item in chosenServers" :key="item.id" class="compare-chip">{{ item.name }} <button :aria-label="'移除 ' + item.name" @click="toggleCompare(item.id)">×</button></span></div>
          <button type="button" @click="chosen = []; showComparison = false">清空</button><button type="button" class="market-primary" :disabled="chosenServers.length < 2" @click="showComparison = true">对比规格</button>
        </div>

        <Teleport to="body">
          <div v-if="detail" class="modal-overlay" @click.self="detail = null"><section class="modal-content glass-card market-dialog" role="dialog" aria-modal="true" aria-label="机型详情" @keydown.esc="detail = null">
            <header class="market-heading"><h2>{{ detail.name }}</h2><button autofocus type="button" @click="detail = null">关闭</button></header>
            <p>{{ detail.description || '暂无额外说明。提交申请前可向管理员确认机房和系统环境。' }}</p>
            <dl class="market-detail-grid"><div v-for="[label, format] in compareRows" :key="label"><dt>{{ label }}</dt><dd>{{ format(detail) }}</dd></div></dl>
            <p>此处为月租参考价，提交时计算租期总价，审批后才占用库存。</p>
            <button class="market-primary" type="button" @click="openApplyModal(detail); detail = null">申请此机型</button>
          </section></div>
          <div v-if="showComparison" class="modal-overlay" @click.self="showComparison = false"><section class="modal-content glass-card market-dialog compare-dialog" role="dialog" aria-modal="true" aria-label="机型对比" @keydown.esc="showComparison = false">
            <header class="market-heading"><h2>机型对比</h2><button autofocus type="button" @click="showComparison = false">关闭</button></header>
            <div class="compare-table"><table><thead><tr><th scope="col">规格</th><th v-for="item in chosenServers" :key="item.id" scope="col">{{ item.name }}</th></tr></thead>
              <tbody><tr v-for="[label, format] in compareRows" :key="label"><th scope="row">{{ label }}</th><td v-for="item in chosenServers" :key="item.id">{{ format(item) }}</td></tr></tbody>
            </table></div>
          </section></div>
        </Teleport>
      </section>

      <div v-if="clientTab === 'my_apps'" class="my-apps-container fade-in">
        <div class="tools-row"><label>租期 <select aria-label="租期" v-model="myRentFilter" class="flat-input glass-input" @change="loadMyApps()"><option value="">全部租期</option><option value="due_soon">30 天内到期</option><option value="expired">已到期未结单</option></select></label></div>
        <div class="app-list">
          <div v-for="app in myApplications" :key="app.id" class="my-app-card glass-card">
            <div class="app-head">
              <h3 class="app-title">📦 {{ app.server_name || '已下架的节点' }}</h3>
              <span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span>
            </div>
            <div class="app-details">
              <span><strong>申请人:</strong> {{ app.customer_name }}</span>
              <span><strong>时长：</strong>{{ app.duration_months }} 个月</span>
              <span><strong>申请报价：</strong>¥{{ app.quoted_total }}</span>
              <span><strong>工单：</strong>#{{ app.id }}</span>
            </div>
            <p v-if="app.expires_at" class="lease-line">到期：{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></p>
            <div class="renew-actions" v-if="app.status === 'Approved' || app.renewal_count">
              <button v-if="app.expires_at && app.renewal_price_cents && !app.pending_renewal_id" class="cancel-btn" @click="openRenewal(app)" :disabled="busy">申请续租</button>
              <button v-if="app.renewal_count" class="cancel-btn" @click="toggleRenewalHistory(app.id)" :disabled="busy">续租记录</button>
              <span v-if="app.pending_renewal_id" class="lease-tag due_soon">续租待审批</span>
              <button v-if="app.pending_renewal_id" class="cancel-btn" @click="withdrawRenewal(app.id, app.pending_renewal_id)" :disabled="busy">撤回续租</button>
            </div>
            <div v-if="renewalFor?.id === app.id" class="renew-panel">
              <h4>申请续租</h4>
              <label>续租月数 <input aria-label="续租月数" type="number" min="1" max="12" step="1" v-model.number="renewalDraft.months"></label>
              <label>续租备注 <textarea aria-label="续租备注" v-model.trim="renewalDraft.note" maxlength="500" placeholder="选填"></textarea></label>
              <p>当前到期：{{ formatExpiry(renewalFor.expires_at) }}</p>
              <p>续租月价 ¥{{ money(renewalFor.renewal_price_cents) }}<span v-if="renewMonthsValid">，预计合计 ¥{{ money(renewalFor.renewal_price_cents * renewalDraft.months) }}</span></p>
              <p>未到期从原到期日顺延；已到期从批准日重新起算。不在线扣款。</p>
              <div class="renew-actions"><button class="submit-btn" @click="submitRenewal" :disabled="!renewMonthsValid || busy">提交续租</button><button class="cancel-btn" @click="renewalFor = null">取消</button></div>
            </div>
            <div v-if="ownRenewals[app.id]" class="renew-panel">
              <h4>续租记录</h4>
              <ul class="renew-history">
                <li v-for="entry in ownRenewals[app.id]" :key="entry.id">
                  <strong>#{{ entry.id }} · {{ labels[entry.status] }}</strong> · {{ entry.months }} 个月 · ¥{{ entry.quoted_total }}
                  <span v-if="entry.new_expires_at"> · 新到期 {{ formatExpiry(entry.new_expires_at) }}</span>
                  <span v-if="entry.reason"> · {{ entry.reason }}</span>
                </li>
              </ul>
              <div class="renew-actions"><button class="cancel-btn" @click="loadRenewalHistory(app.id, -1)" :disabled="!(ownRenewalPages[app.id] > 0) || busy">上页</button><button class="cancel-btn" @click="loadRenewalHistory(app.id, 1)" :disabled="ownRenewals[app.id].length < pageSize || busy">下页</button></div>
            </div>
            <p v-if="app.reason">拒绝原因：{{ app.reason }}</p>
            <button v-if="app.status === 'Pending'" class="cancel-btn" @click="cancelApp(app.id)" :disabled="busy">撤回申请</button>
            <div v-if="app.status === 'Approved' && app.assigned_info" class="success-info glass-input">
              <div class="success-title">🎉 节点分配信息 (请妥善保管)</div><pre>{{ app.assigned_info }}</pre>
            </div>
          </div>
          <div class="tools-row" v-if="myPage || myApplications.length === pageSize"><button class="cancel-btn" @click="loadMyApps(myPage - 1)" :disabled="!myPage || busy">上一页</button><span>第 {{ myPage + 1 }} 页</span><button class="cancel-btn" @click="loadMyApps(myPage + 1)" :disabled="myApplications.length < pageSize || busy">下一页</button></div>
          <div v-if="myApplications.length === 0" class="empty-state"><span class="empty-icon">📭</span><p>暂无申请记录</p></div>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay">
        <div class="modal-content glass-card blur-heavy" role="dialog" aria-modal="true">
          <h3 class="modal-title">节点资源申请</h3><p v-if="error" class="message-error" role="alert">{{ error }}</p>
          <div class="selected-info"><span class="info-icon">💡</span> 您正在申请：<strong>{{ selectedServer?.name }}</strong></div>
          <div class="form-group"><label>真实姓名/团队</label><input v-model="form.customer_name" class="flat-input glass-input" /></div>
          <div class="form-group"><label>联系方式</label><input v-model="form.contact" class="flat-input glass-input" /></div>
          <div class="form-group"><label>申请时长 (月)</label><input type="number" v-model.number="form.duration_months" min="1" max="36" class="flat-input glass-input" /></div>
          <div class="form-group"><label>用途说明 (研究方向/环境需求)</label><textarea v-model="form.usage_desc" class="flat-input glass-input"></textarea></div>
          <p v-if="estimate">预计合计：¥{{ estimate }}，不在线扣款。</p><div class="modal-actions"><button class="cancel-btn" @click="showModal = false; error = ''">取消</button><button class="submit-btn" @click="submitApply" :disabled="busy">提交申请单</button></div>
        </div>
      </div>
    </Teleport>

    <div v-if="currentUser && currentUser.role === 'admin'" class="admin-dashboard-layout content-layer">
      <aside class="admin-sidebar">
        <ul class="admin-menu">
          <li :class="{ active: adminTab === 'dashboard' }" @click="switchAdminTab('dashboard')"><span class="menu-icon">📊</span> 数据看板</li>
          <li :class="{ active: adminTab === 'applications' }" @click="switchAdminTab('applications')"><span class="menu-icon">📋</span> 工单审批</li>
          <li :class="{ active: adminTab === 'renewals' }" @click="switchAdminTab('renewals')"><span class="menu-icon">🗓</span> 续租审批</li>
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
          <div class="tools-row">
            <button class="cancel-btn" @click="openRentQueue('due_soon')">30 天内到期：{{ stats.due_soon ?? 0 }}</button>
            <button class="cancel-btn" @click="openRentQueue('expired')">已到期未结单：{{ stats.expired ?? 0 }}</button>
            <button class="cancel-btn" @click="switchAdminTab('renewals')">待审续租：{{ stats.pending_renewals ?? 0 }}</button>
          </div>
          <p>到期仅提示，不会自动回收资源或释放库存。</p>
          <button class="cancel-btn" @click="downloadSummary" :disabled="busy">下载运营汇总 CSV</button>
        </div>

        <div v-if="adminTab === 'applications'" class="apps-tab fade-in">
          <h2 class="page-title">资源调度与审批中心</h2>
          <div class="tools-row"><label>工单状态 <select v-model="statusFilter" class="flat-input glass-input" @change="changeStatusFilter"><option value="">全部</option><option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option></select></label><label>租期 <select aria-label="租期" v-model="adminRentFilter" class="flat-input glass-input" @change="changeRentFilter"><option value="">全部租期</option><option value="due_soon">30 天内到期</option><option value="expired">已到期未结单</option></select></label></div>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>申请方</th><th>需求机型</th><th>周期</th><th>当前状态</th><th>操作调度</th></tr></thead>
              <tbody>
                <tr v-for="app in allApplications" :key="app.id">
                  <td><div class="user-name">{{ app.customer_name }}</div><div class="user-contact">{{ app.contact }}</div></td>
                  <td class="bold-text">{{ app.server_name || '已下架节点' }}</td>
                  <td>{{ app.duration_months }} 个月<br>¥{{ app.quoted_total }}<details><summary>申请用途</summary>{{ app.usage_desc }}</details></td>
                  <td><span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span><div v-if="app.expires_at" class="lease-line">{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></div></td>
                  <td class="action-cell">
                    <div v-if="app.status === 'Pending'" class="action-form">
                      <textarea v-model="approvalDrafts[app.id]" placeholder="填写节点标识及交接方式。不要填写密码或密钥。" class="flat-input small-input glass-input"></textarea>
                      <div class="action-buttons">
                        <button class="btn-pass" :disabled="busy" @click="approveApp(app.id, approvalDrafts[app.id])">开通交付</button>
                        <button class="btn-reject" :disabled="busy" @click="rejectApp(app.id)">驳回</button>
                      </div>
                    </div>
                    <div v-else class="action-finished">
                      <span v-if="app.reason">{{ app.reason }}</span>
                      <button v-if="app.status === 'Approved'" class="btn-reject" :disabled="busy" @click="completeApp(app.id)">确认回收并结单</button>
                    </div>
                    <button class="btn-edit" @click="showHistory(app)">查看流转记录</button>
                    <ul v-if="app.history"><li v-for="h in app.history" :key="h.id">{{ labels[h.from_status] }} → {{ labels[h.to_status] }} · {{ h.actor }} · {{ new Date(h.created_at).toLocaleString() }}</li><li v-if="!app.history.length">尚未处理</li></ul>
                  </td>
                </tr>
                <tr v-if="!allApplications.length"><td colspan="5">暂无工单</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="adminPage || allApplications.length === pageSize"><button class="cancel-btn" @click="loadAdminData(adminPage - 1)" :disabled="!adminPage || busy">上一页</button><span>第 {{ adminPage + 1 }} 页</span><button class="cancel-btn" @click="loadAdminData(adminPage + 1)" :disabled="allApplications.length < pageSize || busy">下一页</button></div>
        </div>

        <div v-if="adminTab === 'renewals'" class="apps-tab fade-in">
          <h2 class="page-title">续租审批</h2>
          <p>批准只延长现有租期，同一台机器不会再扣一份库存。</p>
          <div class="tools-row"><label>续租状态 <select aria-label="续租状态" class="flat-input glass-input" v-model="renewalStatusFilter" @change="loadRenewalQueue()"><option value="Pending">待审批</option><option value="Approved">已批准</option><option value="Rejected">已拒绝</option><option value="Cancelled">已撤回</option></select></label></div>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>申请</th><th>续租报价</th><th>租期</th><th>处理</th></tr></thead>
              <tbody>
                <tr v-for="entry in renewalQueue" :key="entry.id">
                  <td><strong>{{ entry.server_name }}</strong><br>{{ entry.customer_name }} · 原工单 #{{ entry.application_id }}<p v-if="entry.note">{{ entry.note }}</p></td>
                  <td>{{ entry.months }} 个月 · ¥{{ entry.quoted_total }}<br><small>申请时锁定 ¥{{ money(entry.price_cents) }}/月</small></td>
                  <td>申请时到期：{{ formatExpiry(entry.base_expires_at) }}<br><span v-if="entry.new_expires_at">新到期：{{ formatExpiry(entry.new_expires_at) }}</span></td>
                  <td><div v-if="entry.status === 'Pending'" class="renew-actions">
                    <button class="btn-pass" :disabled="busy" @click="approveRenewal(entry.id)">批准续租</button>
                    <button class="btn-reject" :disabled="busy" @click="rejectRenewal(entry.id)">拒绝续租</button>
                  </div>
                  <span v-else>{{ entry.status === 'Approved' ? '已批准' : labels[entry.status] }}<span v-if="entry.decided_by_username"> · {{ entry.decided_by_username }}</span><span v-if="entry.reason"> · {{ entry.reason }}</span></span></td>
                </tr>
                <tr v-if="!renewalQueue.length"><td colspan="4">暂无续租申请</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="renewalPage || renewalQueue.length === pageSize"><button class="cancel-btn" @click="loadRenewalQueue(renewalPage - 1)" :disabled="!renewalPage || busy">上一页</button><span>第 {{ renewalPage + 1 }} 页</span><button class="cancel-btn" @click="loadRenewalQueue(renewalPage + 1)" :disabled="renewalQueue.length < pageSize || busy">下一页</button></div>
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
                  <td style="color: #111827; font-weight: bold;">¥ {{ server.price_monthly }}/月<br>可交付 {{ server.available }} / {{ server.stock }} 台</td>
                  <td><button class="btn-edit" @click="openServerModal(server)">编辑</button><button class="btn-reject" style="margin-left:8px;" @click="toggleServer(server)">{{ server.active ? "下架" : "上架" }}</button></td>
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
        <div class="modal-content glass-card blur-heavy" role="dialog" aria-modal="true" style="max-width: 600px;">
          <h3 class="modal-title">{{ isEditingServer ? '编辑节点配置' : '发布新算力节点' }}</h3><p v-if="error" class="message-error" role="alert">{{ error }}</p>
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
            <div class="form-group half"><label>月付价格 (¥)</label><input type="number" step="0.01" min="0.01" v-model="newServer.price_monthly" class="flat-input glass-input" /></div>
          </div>
          <div class="form-row">
            <div class="form-group half"><label>机房地区</label><input v-model.trim="newServer.region" maxlength="60" class="flat-input glass-input"></div>
            <div class="form-group half"><label>存储规格</label><input v-model.trim="newServer.storage" maxlength="100" class="flat-input glass-input"></div>
          </div>
          <div class="form-row">
            <div class="form-group half"><label>GPU 卡数（可选）</label><input type="number" v-model.number="newServer.gpu_count" min="1" max="32" class="flat-input glass-input"></div>
            <div class="form-group half"><label>单卡显存（GB，可选）</label><input type="number" v-model.number="newServer.vram_gb" min="1" max="2048" class="flat-input glass-input"></div>
          </div>
          <div class="form-group"><label>机型说明</label><textarea v-model.trim="newServer.description" maxlength="1000" class="flat-input glass-input"></textarea></div>
          <div class="form-group"><label>总库存（台）</label><input type="number" v-model.number="newServer.stock" min="1" max="10000" class="flat-input glass-input"></div>
          <div class="modal-actions"><button class="cancel-btn" @click="showServerAdminModal = false; error = ''">取消</button><button class="submit-btn" @click="saveServer" :disabled="busy">{{ isEditingServer ? '保存修改' : '确认发布' }}</button></div>
        </div>
      </div>
    </Teleport>

    <footer class="app-footer glass-panel-bottom" v-if="globalSettings.copyright">
      {{ globalSettings.copyright }}
    </footer>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { catalogResults, emptyCatalogFilters } from './catalog.js'

const currentUser = ref(null)
const isLoginMode = ref(true)
const authForm = ref({ username: '', password: '' })
const clientTab = ref('portal')
const servers = ref([])
const myApplications = ref([])
const showModal = ref(false)
const selectedServer = ref(null)
const blankApply = () => ({ customer_name: '', contact: '', usage_desc: '', duration_months: 1 })
const form = ref(blankApply())
const adminTab = ref('dashboard')
const stats = ref({ total: 0, pending: 0, approved: 0 })
const allApplications = ref([])
const approvalDrafts = ref({})
const renewalFor = ref(null)
const renewalDraft = ref({ months: 1, note: '' })
const renewMonthsValid = computed(() => Number.isInteger(renewalDraft.value.months) && renewalDraft.value.months >= 1 && renewalDraft.value.months <= 12)
const ownRenewals = ref({})
const ownRenewalPages = ref({})
const renewalQueue = ref([])
const renewalStatusFilter = ref('Pending')
const renewalPage = ref(0)
const money = cents => (cents / 100).toFixed(2)
const showServerAdminModal = ref(false)
const isEditingServer = ref(false)
const editingServerId = ref(null)
const blankServer = () => ({ name: '', cpu: '', gpu: '', memory: '', bandwidth: '', defense: '', price_monthly: '', stock: 1, region: '', storage: '', gpu_count: '', vram_gb: '', description: '' })
const newServer = ref(blankServer())
const globalSettings = ref({ platform_name: '算力租赁管理平台', copyright: '', bg_image: '', company_intro: '', enterprise_desc: '', contact_info: '' })
const editSettings = ref({ ...globalSettings.value })
const pwdForm = ref({ old_password: '', new_password: '', confirm_password: '' })
const catalog = ref(emptyCatalogFilters())
const chosen = ref([])
const detail = ref(null)
const showComparison = ref(false)
const statusFilter = ref('')
const myRentFilter = ref('')
const adminRentFilter = ref('')
const myPage = ref(0)
const adminPage = ref(0)
const pageSize = 25
const busy = ref(false)
const notice = ref('')
const error = ref('')
const labels = { Pending: '待审批', Approved: '已交付', Rejected: '已拒绝', Cancelled: '已撤回', Completed: '已结单' }
const leaseLabels = { active: '租期内', due_soon: '即将到期', expired: '已到期' }
const formatExpiry = value => new Date(value).toLocaleString('zh-CN', { hour12: false })
const filteredServers = computed(() => catalogResults(servers.value, catalog.value))
const availableModels = computed(() => servers.value.filter(item => item.available > 0).length)
const regions = computed(() => [...new Set(servers.value.map(item => item.region).filter(Boolean))].sort((a,b) => a.localeCompare(b,'zh-CN')))
const resetCatalog = () => { catalog.value = emptyCatalogFilters() }
const chosenServers = computed(() => chosen.value.map(id => servers.value.find(item => item.id === id)).filter(Boolean))
const toggleCompare = (id) => {
  if (chosen.value.includes(id)) chosen.value = chosen.value.filter(item => item !== id)
  else if (chosen.value.length < 3) chosen.value = [...chosen.value, id]
}
const gpuLabel = item => item.gpu?.trim() ? (item.gpu_count ? item.gpu_count + ' × ' : '') + item.gpu : '无独立 GPU'
const vramLabel = item => item.gpu?.trim() ? (item.vram_gb ? item.vram_gb + ' GB / 卡' : '待确认') : '不适用'
const compareRows = [
  ['GPU', gpuLabel], ['单卡显存', vramLabel], ['CPU', i => i.cpu], ['内存', i => i.memory],
  ['存储', i => i.storage || '待确认'], ['网络', i => i.bandwidth], ['地区', i => i.region || '待确认'],
  ['库存', i => i.available ? i.available + ' 台可交付' : '候补'], ['月租', i => '¥' + i.price_monthly + ' / 台'],
]
const estimate = computed(() => {
  const months = Number(form.value.duration_months)
  return selectedServer.value && Number.isInteger(months) && months >= 1 && months <= 36
    ? (selectedServer.value.price_cents * months / 100).toFixed(2) : ''
})

const clearSession = () => {
  sessionStorage.removeItem('rental.session')
  currentUser.value = null
  servers.value = []
  chosen.value = []; detail.value = null; showComparison.value = false; resetCatalog()
  myApplications.value = []
  allApplications.value = []
  approvalDrafts.value = {}
  renewalFor.value = null; ownRenewals.value = {}; ownRenewalPages.value = {}; renewalQueue.value = []; renewalStatusFilter.value = 'Pending'; renewalPage.value = 0
  notice.value = ''
  error.value = ''
  authForm.value = { username: '', password: '' }
  showModal.value = false
  showServerAdminModal.value = false
  selectedServer.value = null
  form.value = blankApply()
  myPage.value = 0
  adminPage.value = 0
  statusFilter.value = ''
  myRentFilter.value = ''
  adminRentFilter.value = ''
  pwdForm.value = { old_password: '', new_password: '', confirm_password: '' }
}

const api = async (path, { method = 'GET', body } = {}) => {
  const token = sessionStorage.getItem('rental.session')
  const headers = {}
  if (token) headers.Authorization = 'Bearer ' + token
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const response = await fetch('/api' + path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) })
  if (response.status === 204) return null
  const data = await response.json().catch(() => ({}))
  if (!response.ok) {
    if (response.status === 401 && token) clearSession()
    const detail = typeof data.detail === 'string' ? data.detail : response.status === 422 ? '请检查输入格式、长度和数值范围。' : '请求未成功，请稍后重试。'
    throw new Error(detail)
  }
  return data
}

const run = async (work) => {
  if (busy.value) return
  busy.value = true
  error.value = ''
  notice.value = ''
  try { await work() } catch (e) { error.value = e instanceof TypeError ? '无法连接服务，请稍后再试。' : e.message }
  finally { busy.value = false }
}
const fetchGlobalSettings = async () => {
  const values = await api('/settings')
  globalSettings.value = { ...globalSettings.value, ...values }
  editSettings.value = { ...globalSettings.value }
}
const fetchServerData = async () => {
  servers.value = await api(currentUser.value?.role === 'admin' ? '/admin/servers' : '/servers')
  const ids = new Set(servers.value.map(item => item.id))
  chosen.value = chosen.value.filter(id => ids.has(id))
}
const fetchServers = () => run(fetchServerData)
const fetchMyData = async (page = 0) => {
  const query = new URLSearchParams({ limit: pageSize, offset: page * pageSize })
  if (myRentFilter.value) query.set('rental_window', myRentFilter.value)
  myApplications.value = await api('/me/applications?' + query)
  myPage.value = page
}
const loadMyApps = (page = 0) => run(() => fetchMyData(page))
const fetchAdminData = async (page = 0) => {
  const query = new URLSearchParams({ limit: pageSize, offset: page * pageSize })
  if (statusFilter.value) query.set('status', statusFilter.value)
  if (adminRentFilter.value) query.set('rental_window', adminRentFilter.value)
  const [summary, entries] = await Promise.all([api('/admin/stats'), api('/admin/applications?' + query)])
  stats.value = summary
  allApplications.value = entries
  adminPage.value = page
}
const loadAdminData = (page = 0) => run(() => fetchAdminData(page))
const changeStatusFilter = () => {
  if (statusFilter.value !== 'Approved') adminRentFilter.value = ''
  loadAdminData()
}
const changeRentFilter = () => {
  if (adminRentFilter.value) statusFilter.value = 'Approved'
  loadAdminData()
}
const openRentQueue = window => {
  adminTab.value = 'applications'
  adminRentFilter.value = window
  changeRentFilter()
}
const handleAuth = () => run(async () => {
  if (!/^[a-zA-Z0-9_.-]{3,50}$/.test(authForm.value.username.trim())) throw new Error('用户名需为 3–50 位字母、数字、点、下划线或短横线。')
  if (!authForm.value.password || (!isLoginMode.value && authForm.value.password.length < 10)) throw new Error('请输入密码；新账号密码至少 10 位。')
  const data = await api(isLoginMode.value ? '/login' : '/register', { method: 'POST', body: authForm.value })
  authForm.value.password = ''
  if (!isLoginMode.value) { isLoginMode.value = true; notice.value = '注册成功，请登录。'; return }
  sessionStorage.setItem('rental.session', data.access_token)
  currentUser.value = data.user
  clientTab.value = 'portal'
  adminTab.value = 'dashboard'
  if (data.user.role === 'admin') await fetchAdminData()
})
const logout = () => run(async () => {
  try { await api('/logout', { method: 'POST' }) }
  finally { clearSession() }
})
const openApplyModal = (server) => { selectedServer.value = server; form.value = blankApply(); showModal.value = true }
const submitApply = () => run(async () => {
  await api('/applications', { method: 'POST', body: { server_id: selectedServer.value.id, ...form.value } })
  showModal.value = false
  clientTab.value = 'my_apps'
  myRentFilter.value = ''
  await fetchMyData()
  notice.value = '申请已提交，报价已保留，管理员审批后才会占用库存。'
})
const cancelApp = (id) => {
  if (!confirm('撤回这条待审批申请？')) return
  run(async () => { await api('/me/applications/' + id + '/cancel', { method: 'POST' }); await fetchMyData(myPage.value); notice.value = '申请已撤回。' })
}
const switchAdminTab = (tab) => {
  adminTab.value = tab
  if (tab === 'dashboard' || tab === 'applications') loadAdminData()
  if (tab === 'products') fetchServers()
  if (tab === 'renewals') { renewalStatusFilter.value = 'Pending'; loadRenewalQueue() }
}
const decide = (id, body) => run(async () => {
  await api('/admin/applications/' + id, { method: 'PUT', body })
  delete approvalDrafts.value[id]
  await fetchAdminData()
  notice.value = '工单已更新。'
})
const approveApp = (id, info) => decide(id, { status: 'Approved', assigned_info: (info || '').trim() })
const rejectApp = (id) => {
  const reason = prompt('请填写让申请人看到的拒绝原因')
  if (reason?.trim()) decide(id, { status: 'Rejected', reason: reason.trim() })
}
const completeApp = (id) => {
  if (confirm('请先确认实际资源已回收。结单后库存会释放，交付说明会清除。')) decide(id, { status: 'Completed' })
}
const showHistory = (entry) => run(async () => {
  const history = await api('/admin/applications/' + entry.id + '/history')
  entry.history = history
})
const openServerModal = (server) => {
  isEditingServer.value = Boolean(server)
  editingServerId.value = server?.id
  newServer.value = Object.fromEntries(Object.entries(blankServer()).map(([k, v]) => [k, server?.[k] ?? v]))
  showServerAdminModal.value = true
}
const saveServer = () => run(async () => {
  const endpoint = isEditingServer.value ? '/admin/servers/' + editingServerId.value : '/admin/servers'
  const body = { ...newServer.value, gpu_count: newServer.value.gpu_count === '' ? null : newServer.value.gpu_count, vram_gb: newServer.value.vram_gb === '' ? null : newServer.value.vram_gb }
  await api(endpoint, { method: isEditingServer.value ? 'PUT' : 'POST', body })
  showServerAdminModal.value = false
  await fetchServerData()
  notice.value = '节点配置已保存。'
})
const toggleServer = (server) => {
  if (server.active && !confirm('下架后不能提交新申请或交付已有待审批申请。历史记录会保留，确定下架？')) return
  run(async () => {
    await api('/admin/servers/' + server.id + '/availability?active=' + !server.active, { method: 'PUT' })
    await fetchServerData(); notice.value = server.active ? '节点已下架。' : '节点已重新上架。'
  })
}
const openRenewal = app => { renewalFor.value = app; renewalDraft.value = { months: 1, note: '' } }
const getRenewalHistory = async (id, page = 0) => {
  ownRenewals.value[id] = await api('/me/applications/' + id + '/renewals?limit=' + pageSize + '&offset=' + page * pageSize)
  ownRenewalPages.value[id] = page
}
const toggleRenewalHistory = id => {
  if (ownRenewals.value[id]) { delete ownRenewals.value[id]; delete ownRenewalPages.value[id] }
  else run(() => getRenewalHistory(id))
}
const loadRenewalHistory = (id, direction) => run(() => getRenewalHistory(id, Math.max(0, ownRenewalPages.value[id] + direction)))
const submitRenewal = () => run(async () => {
  const entry = renewalFor.value
  if (!entry || !renewMonthsValid.value) return
  try {
    await api('/me/applications/' + entry.id + '/renewals', { method:'POST', body:{
      months:renewalDraft.value.months, note:renewalDraft.value.note, expected_price_cents:entry.renewal_price_cents, expected_expiry:entry.expires_at,
    } })
  } catch (e) {
    renewalFor.value = null
    await fetchMyData(myPage.value)
    throw e
  }
  renewalFor.value = null
  await fetchMyData(myPage.value)
  await getRenewalHistory(entry.id)
  notice.value = '续租申请已提交，等待管理员审批。'
})
const withdrawRenewal = (application, renewal) => {
  if (!confirm('撤回这笔续租申请？原订单仍有效。')) return
  run(async () => {
    await api('/me/renewals/' + renewal + '/cancel', { method:'POST' })
    await fetchMyData(myPage.value)
    await getRenewalHistory(application)
    notice.value = '续租已撤回，原租期不变。'
  })
}
const fetchRenewalQueue = async (page = 0) => {
  const q = new URLSearchParams({ status:renewalStatusFilter.value, limit:pageSize, offset:page * pageSize })
  renewalQueue.value = await api('/admin/renewals?' + q)
  renewalPage.value = page
}
const loadRenewalQueue = (page = 0) => run(() => fetchRenewalQueue(page))
const changeRenewal = (id, data) => run(async () => {
  await api('/admin/renewals/' + id, { method:'PUT', body:data })
  await fetchRenewalQueue(renewalPage.value)
  notice.value = data.status === 'Approved' ? '续租已批准，原租期已更新。' : '续租已拒绝，原租期不变。'
})
const approveRenewal = id => {
  if (confirm('批准后会延长原租期，不会增加库存占用。确认批准？')) changeRenewal(id, {status:'Approved'})
}
const rejectRenewal = id => {
  const reason = prompt('请填写拒绝续租的原因')
  if (reason?.trim()) changeRenewal(id, {status:'Rejected', reason:reason.trim()})
}
const downloadSummary = () => run(async () => {
  const token = sessionStorage.getItem('rental.session')
  const response = await fetch('/api/admin/reports/summary.csv', { headers: { Authorization: 'Bearer ' + token } })
  if (!response.ok) throw new Error('报表服务暂不可用，请稍后再试。')
  const link = document.createElement('a')
  const url = URL.createObjectURL(await response.blob())
  link.href = url
  link.download = 'rental-summary.csv'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
  notice.value = '运营汇总已生成。'
})
const saveSettings = () => run(async () => {
  const { id, ...body } = editSettings.value
  await api('/admin/settings', { method: 'PUT', body })
  await fetchGlobalSettings()
  notice.value = '平台配置已更新。'
})
const changePassword = () => run(async () => {
  const { old_password, new_password, confirm_password } = pwdForm.value
  if (new_password !== confirm_password) throw new Error('两次输入的新密码不一致。')
  if (new_password.length < 10) throw new Error('新密码至少 10 位。')
  await api('/me/password', { method: 'PUT', body: { old_password, new_password } })
  clearSession()
  notice.value = '密码已更新，请重新登录。'
})
onMounted(() => run(async () => {
  await fetchGlobalSettings()
  if (sessionStorage.getItem('rental.session')) {
    currentUser.value = await api('/me')
    if (currentUser.value.role === 'admin') await fetchAdminData()
  }
}))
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

.message { position: sticky; top: 72px; z-index: 30; margin: 10px auto; max-width: 88vw; padding: 10px 18px; border: 1px solid #a7f3d0; border-radius: 8px; background: #ecfdf5; color: #065f46; }
.message-error { color: #991b1b; border-color: #fecaca; background: #fef2f2; }
.tools-row { display: flex; gap: 14px; align-items: center; flex-wrap: wrap; margin: 14px 0; }
.tools-row label { display: flex; gap: 8px; align-items: center; }
.tools-row input:not([type=checkbox]) { width: min(270px, 52vw); }
button.toggle-text { background: transparent; border: 0; }
button:disabled { cursor: not-allowed; opacity: .6; }
.table-container { overflow-x: auto; }
.modal-content { max-height: 88vh; overflow-y: auto; }
@media (max-width: 700px) {
  .admin-dashboard-layout { display: block; }
  .admin-sidebar { width: auto; height: auto; min-height: 0; position: static; }
  .admin-menu { display: flex; flex-wrap: wrap; }
  .admin-content { padding: 16px; min-width: 0; }
  .stats-grid, .portal-sections-grid { grid-template-columns: 1fr; }
  .top-nav { flex-wrap: wrap; gap: 8px; }
}
.lease-line { padding-top: 8px; font-size: .9rem; }
.lease-tag { display: inline-block; margin-left: 4px; padding: 2px 7px; border-radius: 8px; background: #e0e7ff; color: #3730a3; white-space: nowrap; }
.lease-tag.due_soon { background: #fef3c7; color: #92400e; }
.lease-tag.expired { background: #fee2e2; color: #991b1b; }
.market-shell { --market-ink:#10203b; --market-muted:#51627e; --market-line:#dce5f1; --market-accent:#2846c7; max-width:1240px; margin:0 auto; color:var(--market-ink); }
.market-hero { margin:8px 0 24px; padding:30px 36px; display:flex; align-items:center; justify-content:space-between; gap:24px; border-radius:20px; background:linear-gradient(115deg,#112044,#233c8d 72%,#3457c7); color:white; box-shadow:0 14px 40px #18348025; }
.market-eyebrow { font-size:11px; font-weight:700; letter-spacing:.22em; color:#bdccff; }
.market-hero h1 { font-size:clamp(26px,4vw,39px); margin:8px 0 5px; letter-spacing:.02em; }
.market-hero p { color:#e4ebff; margin:8px 0 0; font-size:15px; }
.market-kpis { display:flex; gap:10px; flex-shrink:0; }
.market-kpis div { min-width:88px; padding:11px 16px; text-align:center; border-radius:12px; border:1px solid #8eaafa5c; background:#ffffff12; }
.market-kpis strong,.market-kpis span { display:block; }
.market-kpis strong { font-size:27px; }
.market-kpis span { font-size:12px; color:#e0e8ff; margin-top:4px; }
.market-layout { display:grid; grid-template-columns:244px minmax(0,1fr); gap:20px; align-items:start; }
.market-filter { position:sticky; top:88px; border:1px solid var(--market-line); border-radius:16px; background:#f9fbff; padding:18px; }
.market-heading { display:flex; align-items:center; justify-content:space-between; gap:12px; }
.market-heading h2,.market-result-head h2 { font-size:18px; margin:0; color:#142648; }
.market-filter label { display:grid; gap:6px; margin-top:14px; font-weight:600; font-size:13px; }
.market-filter input:not([type=checkbox]),.market-filter select,.market-result-head select { box-sizing:border-box; width:100%; min-width:0; height:38px; border:1px solid #cad8ed; border-radius:8px; background:white; padding:0 9px; color:#22334e; font:inherit; }
.market-filter label.market-checkbox { display:flex; align-items:center; gap:8px; }
.market-filter label.market-checkbox input { accent-color:var(--market-accent); }
.market-result-head { display:flex; align-items:center; justify-content:space-between; gap:10px; margin:0 0 12px; }
.market-result-head label { display:flex; align-items:center; gap:8px; font-size:13px; white-space:nowrap; }
.market-result-head h2 span { font-size:12px; font-weight:500; color:var(--market-muted); padding-left:7px; white-space:nowrap; }
.market-card { background:#fff; border:1px solid var(--market-line); border-radius:16px; padding:18px 20px; margin-bottom:13px; box-shadow:0 5px 18px #1f3b6210; }
.market-card-heading,.market-card-footer { display:flex; align-items:center; justify-content:space-between; gap:12px; }
.market-card-heading h3 { margin:7px 0 3px; font-size:20px; overflow-wrap:anywhere; }
.market-card-heading p { color:#334e78; margin:0; font-size:13px; overflow-wrap:anywhere; }
.machine-tags { display:flex; flex-wrap:wrap; gap:6px; }
.machine-tags span { padding:3px 7px; border-radius:6px; color:#25467a; background:#eaf1fd; font-size:11px; overflow-wrap:anywhere; }
.stock-pill { flex-shrink:0; align-self:flex-start; padding:6px 10px; border-radius:80px; background:#e5f7ef; color:#176449; font-size:12px; font-weight:700; white-space:nowrap; }
.stock-pill.stock-wait { background:#ffedd5; color:#92400e; }
.machine-specs,.market-detail-grid { display:grid; grid-template-columns:repeat(5,minmax(0,1fr)); gap:8px; margin:15px 0; }
.machine-specs div,.market-detail-grid div { background:#f3f7fd; padding:8px 9px; border-radius:8px; }
.machine-specs dt,.market-detail-grid dt { color:#526689; font-size:11px; margin-bottom:4px; }
.machine-specs dd,.market-detail-grid dd { margin:0; font-size:13px; font-weight:650; overflow-wrap:anywhere; }
.market-card-footer { padding-top:12px; border-top:1px solid #edf1f7; }
.market-price { white-space:nowrap; }
.market-price strong { color:#1c3281; font-size:22px; }
.market-price span { color:#5b6c86; font-size:12px; }
.market-actions { display:flex; flex-wrap:wrap; justify-content:flex-end; gap:7px; }
.market-shell button,.market-dialog button { border:1px solid #c9d7f0; border-radius:8px; background:#fff; color:#223f85; padding:8px 10px; font-weight:650; cursor:pointer; }
.market-shell button:hover:not(:disabled),.market-dialog button:hover:not(:disabled) { border-color:#355bcb; }
.market-shell button[aria-pressed=true] { background:#e7efff; color:#18379a; }
.market-shell button.market-primary,.market-dialog button.market-primary { background:#2846c7; color:#fff; border-color:#2846c7; }
.market-shell button:focus-visible,.market-shell input:focus-visible,.market-shell select:focus-visible,.market-dialog button:focus-visible { outline:2px solid #436aff; outline-offset:2px; }
.market-empty { border:1px dashed #b5c5e0; border-radius:14px; background:#f8fbff; color:#344a70; padding:28px; text-align:center; }
.compare-tray { position:sticky; bottom:10px; display:flex; align-items:center; flex-wrap:wrap; gap:9px; margin-top:16px; z-index:15; padding:12px 14px; border-radius:12px; border:1px solid #bacbf0; background:#f7faff; box-shadow:0 8px 22px #142b6140; }
.compare-tray>div { display:flex; align-items:center; flex:1; flex-wrap:wrap; gap:6px; min-width:0; }
.compare-chip { padding:4px 5px 4px 8px; background:#e5edfe; color:#183477; border-radius:6px; font-size:12px; overflow-wrap:anywhere; }
.compare-chip button { padding:0 4px; }
.market-dialog { background:#fff; color:#152547; width:min(580px,calc(100vw - 36px)); box-sizing:border-box; overflow-wrap:anywhere; }
.market-dialog p { color:#405575; }
.market-detail-grid { grid-template-columns:repeat(3,minmax(0,1fr)); }
.compare-dialog { width:min(780px,calc(100vw - 36px)); }
.compare-table { overflow:auto; margin-top:12px; }
.compare-table table { border-collapse:collapse; width:100%; min-width:295px; font-size:13px; }
.compare-table th,.compare-table td { padding:9px 8px; border-bottom:1px solid #e0e8f4; text-align:left; }
.compare-table thead th { background:#edf3ff; color:#183787; }
.my-apps-container .tools-row label { white-space:nowrap; }
.my-apps-container .app-details { display:flex; flex-wrap:wrap; gap:6px 15px; }
@media (max-width:880px) {
 .market-layout { grid-template-columns:190px minmax(0,1fr); gap:12px; }
 .market-filter { padding:12px; }
 .machine-specs { grid-template-columns:repeat(3,minmax(0,1fr)); }
 .market-card-footer { align-items:flex-start; flex-direction:column; }
 .market-actions { justify-content:flex-start; }
}
@media (max-width:650px) {
 .market-hero { display:block; padding:18px; margin-bottom:14px; }
 .market-kpis { margin-top:12px; }
 .market-kpis div { min-width:70px; padding:6px 8px; }
 .market-kpis strong { font-size:21px; }
 .market-layout { display:block; }
 .market-filter { position:static; display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:8px 10px; margin-bottom:14px; }
 .market-filter .market-heading { grid-column:1/-1; }
 .market-filter label { margin-top:0; }
 .market-card { padding:13px; }
 .market-card-heading h3 { font-size:16px; }
 .market-actions button { font-size:12px; }
 .market-detail-grid { grid-template-columns:repeat(2,minmax(0,1fr)); }
}
.renew-actions { display:flex; flex-wrap:wrap; align-items:center; gap:8px; margin:9px 0; }
.renew-panel { margin-top:12px; background:#f5f7fd; padding:12px; border:1px solid #dce5f1; border-radius:10px; }
.renew-panel h4 { margin:0 0 8px; }
.renew-panel label { display:grid; gap:4px; margin:8px 0; font-weight:600; }
.renew-panel input,.renew-panel textarea { max-width:100%; box-sizing:border-box; border:1px solid #bfcee8; border-radius:7px; background:white; padding:7px 9px; font:inherit; }
.renew-panel input { max-width:100px; }
.renew-panel p,.renew-history { margin:6px 0; font-size:13px; }
.renew-history li { padding:4px 0; overflow-wrap:anywhere; }
</style>
