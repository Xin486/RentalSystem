<template>
  <div class="app-wrapper">
    <header class="top-nav glass-panel">
      <div class="logo">
        <svg class="brand-mark" aria-hidden="true" viewBox="0 0 32 32"><path d="M16 3 28 10v12l-12 7L4 22V10zM4 10l12 7 12-7M16 17v12M10 7l12 7v5" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"/></svg><span>{{ platformTitle }}</span>
      </div>
      <div class="nav-links">
        <select class="language-select" :aria-label="t('界面语言')" :value="language" @change="changeLanguage">
          <option value="zh-CN" lang="zh-CN">简体中文</option><option value="en" lang="en">English</option>
        </select>
        <template v-if="currentUser">
        <span class="user-welcome">
          <span class="avatar" aria-hidden="true">{{ currentUser.username.slice(0, 1).toUpperCase() }}</span>
          {{ currentUser.username }} 
          <span class="role-tag">{{ currentUser.role === 'admin' ? t('管理员') : t('普通用户') }}</span>
        </span>
        <button v-if="currentUser.role === 'user'" type="button" class="logout-btn-top inbox-toggle" aria-haspopup="dialog"
          :aria-label="noticeUnread ? t('站内通知，{n} 条未读', { n: noticeUnread }) : t('站内通知')" @click="openNotices">
          {{ t('通知') }} <span v-if="noticeUnread" aria-hidden="true">{{ noticeUnread }}</span>
        </button>
        <button class="logout-btn-top" :disabled="busy" @click="logout">{{ t('退出登录') }}</button>
        </template>
      </div>
    </header>
    <div v-if="(error || notice) && !showModal && !showServerAdminModal" :class="['message', { 'message-error': error }]" :role="error ? 'alert' : 'status'">{{ error || notice }}</div>

    <div v-if="!currentUser" class="auth-wrapper content-layer">
      <div class="auth-box glass-card blur-heavy">
        <div class="auth-header">
          <h2>{{ isLoginMode ? t('欢迎回来') : t('创建账号') }}</h2>
          <p class="auth-subtitle">{{ isLoginMode ? t('请登录') + platformTitle : t('注册即可申请高性能计算节点') }}</p>
        </div>
        
        <div class="form-group">
          <label for="auth-user">{{ t('账号') }}</label><input id="auth-user" autocomplete="username" v-model="authForm.username" :placeholder="t('请输入用户名')" class="flat-input glass-input" />
        </div>
        <div class="form-group">
          <label for="auth-password">{{ t('密码') }}</label><input id="auth-password" :autocomplete="isLoginMode ? 'current-password' : 'new-password'" type="password" v-model="authForm.password" :placeholder="t('请输入密码')" class="flat-input glass-input" @keyup.enter="handleAuth" />
        </div>
        
        <button class="submit-btn full-width" :disabled="busy" @click="handleAuth">{{ isLoginMode ? t('登 录') : t('立 即 注 册') }}</button>
        <button type="button" class="toggle-text" @click="isLoginMode = !isLoginMode; error = ''">{{ isLoginMode ? t('没有账号？点击注册 ➔') : t('已有账号？返回登录 ➔') }}</button>
      </div>
    </div>

    <div v-if="currentUser && currentUser.role === 'user'" class="client-view content-layer">
      <nav class="client-tabs" :aria-label="t('客户导航')">
        <button :class="['tab-btn', { active: clientTab === 'portal' }]" :aria-current="clientTab === 'portal' ? 'page' : undefined" @click="clientTab = 'portal'">{{ t('门户首页') }}</button>
        <button :class="['tab-btn', { active: clientTab === 'market' }]" :aria-current="clientTab === 'market' ? 'page' : undefined" @click="clientTab = 'market'; fetchServers()">{{ t('租赁大厅') }}</button>
        <button :class="['tab-btn', { active: clientTab === 'my_apps' }]" :aria-current="clientTab === 'my_apps' ? 'page' : undefined" @click="loadMyApps(); clientTab = 'my_apps'">{{ t('我的节点记录') }}</button>
      </nav>

      <div v-if="clientTab === 'portal'" class="portal-container fade-in">
        <section class="portal-hero">
          <div class="portal-copy">
            <p class="market-eyebrow">COMPUTE / WORKSPACE</p>
            <h1>{{ t('为下一项任务') }}<br>{{ t('找到合适的算力') }}</h1>
            <p class="hero-subtitle">{{ t('查看 GPU 与 CPU 节点的配置、库存和月租。选好机型后提交申请，在同一个工作台跟进交付与续租。') }}</p>
            <button class="portal-cta-btn" @click="clientTab = 'market'; fetchServers()">{{ t('立即进入租赁大厅') }}</button>
          </div>
          <div class="portal-art" aria-hidden="true">
            <span>COMPUTE NODE</span>
            <svg viewBox="0 0 300 200" fill="none">
              <g stroke="currentColor" stroke-width="1.4">
                <path d="M66 86 154 36l88 50-88 52zM66 86v26l88 52 88-52V86M154 138v26M66 126v14l88 52 88-52v-14M154 176v16" />
                <path d="m105 86 49-28 49 28-49 28zM121 86l33-19 33 19-33 19zM114 80l-17-10m27 4-17-10m27 3-17-10m54 9 17-10m-7 16 17-10m-7 16 17-10m-32 24 17 10m-27-4 17 10m-27-4 17 10m-56-10-17 10m7-16-17 10m7-16-17 10" />
                <path d="m80 107 11 7m7 4 11 7m7 4 11 7" stroke-width="3"/>
              </g>
              <path d="m137 86 17-10 17 10-17 10z" fill="currentColor"/>
            </svg>
            <span>GPU / CPU</span>
          </div>
        </section>

        <div class="portal-sections-grid">
          <div class="portal-info-card glass-card">
            <h3 class="card-inner-title">{{ t('公司介绍') }}</h3>
            <p class="multiline-text">{{ globalSettings.company_intro || t('在租赁大厅查看各机型规格、库存与月付参考价。') }}</p>
          </div>
          <div class="portal-info-card glass-card">
            <h3 class="card-inner-title">{{ t('企业与技术优势') }}</h3>
            <p class="multiline-text">{{ globalSettings.enterprise_desc || t('提交申请后可在「我的节点记录」跟进审批和交付。') }}</p>
          </div>
        </div>

        <div class="portal-contact-banner glass-card">
          <h3 class="card-inner-title" style="margin-bottom: 12px;">{{ t('联系我们 / 服务通道') }}</h3>
          <p class="multiline-text contact-text">{{ globalSettings.contact_info || t('请联系部署本平台的管理员。') }}</p>
        </div>
      </div>

      <section v-if="clientTab === 'market'" class="market-shell fade-in">
        <header class="market-hero">
          <div><p class="market-eyebrow">{{ t('CATALOG / 算力目录') }}</p><h1>{{ t('算力租赁市场') }}</h1><p>{{ t('按月申请 GPU 与 CPU 节点。先看规格和库存，再比较月租。') }}</p></div>
          <dl class="market-kpis"><div><dt>{{ t('上架机型') }}</dt><dd>{{ servers.length }}</dd></div><div><dt>{{ t('可交付机型') }}</dt><dd>{{ availableModels }}</dd></div></dl>
        </header>
        <div class="market-layout">
          <aside class="market-filter" :aria-label="t('筛选节点')">
            <div class="market-heading"><h2>{{ t('筛选节点') }}</h2><button type="button" @click="resetCatalog">{{ t('重置') }}</button></div>
            <label>{{ t('搜索规格') }}<input v-model="catalog.query" :placeholder="t('如 A100、南京、EPYC')"></label>
            <label>{{ t('节点类型') }}<select :aria-label="t('节点类型')" v-model="catalog.kind"><option value="">{{ t('全部类型') }}</option><option value="gpu">{{ t('GPU 节点') }}</option><option value="cpu">{{ t('CPU 节点') }}</option></select></label>
            <label>{{ t('机房地区') }}<select :aria-label="t('机房地区')" v-model="catalog.region"><option value="">{{ t('全部地区') }}</option><option v-for="region in regions" :key="region" :value="region">{{ region }}</option></select></label>
            <label>{{ t('单卡显存 ≥ GB') }}<input v-model.number="catalog.minVram" type="number" min="0" inputmode="numeric" :placeholder="t('不限')" :aria-label="t('最低单卡显存')"></label>
            <label>{{ t('月预算 ≤ ¥') }}<input v-model.number="catalog.maxPrice" type="number" min="0" step="0.01" inputmode="decimal" :placeholder="t('不限')" :aria-label="t('最高月预算')"></label>
            <label class="market-checkbox"><input v-model="catalog.available" type="checkbox"> {{ t('仅看可交付') }}</label>
            <label class="market-checkbox"><input v-model="onlyFavorites" type="checkbox"> {{ t('仅看收藏') }}</label>
          </aside>
          <div class="market-results">
            <div class="market-result-head"><h2>{{ t('可租机型') }} <span aria-live="polite">{{ t('{n} 项结果', { n: filteredServers.length }) }}</span></h2>
              <label>{{ t('排序') }} <select :aria-label="t('排序')" v-model="catalog.sort"><option value="recommended">{{ t('可交付优先') }}</option><option value="price_asc">{{ t('月价从低到高') }}</option><option value="price_desc">{{ t('月价从高到低') }}</option><option value="vram">{{ t('单卡显存从高到低') }}</option></select></label>
            </div>
            <div class="market-grid">
              <article v-for="server in filteredServers" :key="server.id" class="market-card">
                <div class="machine-topline">
                  <div class="machine-kind">
                    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 7h10v10H7zM10 10h4v4h-4zM9 4v3m6-3v3m-6 10v3m6-3v3M4 9h3m-3 6h3m10-6h3m-3 6h3" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" stroke-linecap="round"/></svg>
                    {{ server.gpu?.trim() ? t('GPU 节点') : t('CPU 节点') }}
                  </div>
                  <div class="machine-availability">
                    <span :class="['stock-pill', { 'stock-wait': !server.available }]">{{ server.available ? t('可交付 {n} 台', { n: server.available }) : t('候补') }}</span>
                    <button class="machine-favorite" type="button" :aria-label="t('收藏机型')" :title="t('收藏机型')" :aria-pressed="favoriteIds.includes(server.id)" @click="toggleFavorite(server.id)"><span aria-hidden="true">{{ favoriteIds.includes(server.id) ? '★' : '☆' }}</span></button>
                  </div>
                </div>
                <div class="market-card-heading">
                  <div class="machine-region">{{ server.region || t('机房未标注') }}</div>
                  <h3>{{ server.name }}</h3>
                  <p>{{ server.gpu?.trim() ? gpuLabel(server) : server.cpu }}</p>
                </div>
                <dl class="machine-specs">
                  <div v-if="server.gpu?.trim()"><dt>{{ t('单卡显存') }}</dt><dd>{{ vramLabel(server) }}</dd></div>
                  <div v-if="server.gpu?.trim()"><dt>CPU</dt><dd>{{ server.cpu }}</dd></div>
                  <div><dt>{{ t('内存') }}</dt><dd>{{ server.memory }}</dd></div>
                  <div><dt>{{ t('存储') }}</dt><dd>{{ server.storage || t('待确认') }}</dd></div>
                  <div><dt>{{ t('带宽') }}</dt><dd>{{ server.bandwidth }}</dd></div>
                </dl>
                <div class="market-card-footer">
                  <div class="market-price"><strong>¥{{ formatMonthly(server.price_monthly) }}</strong><span> {{ t('/ 台 / 月') }}</span></div>
                  <div class="market-actions">
                    <button type="button" :aria-pressed="chosen.includes(server.id)" @click="toggleCompare(server.id)" :disabled="!chosen.includes(server.id) && chosen.length >= 3">{{ chosen.includes(server.id) ? t('已加入对比') : t('加入对比') }}</button>
                    <button type="button" @click="detail = server">{{ t('查看配置') }}</button>
                    <button type="button" class="market-primary" @click="openApplyModal(server)">{{ server.available > 0 ? t('立即申请资源') : t('提交候补申请') }}</button>
                  </div>
                </div>
              </article>
            </div>
            <div v-if="!filteredServers.length" class="market-empty"><strong>{{ t('没有匹配机型') }}</strong><p>{{ onlyFavorites ? t('可取消收藏筛选查看全部机型，或调整其他条件。') : t('可以调整显存、预算或地区，也可以清空全部条件。') }}</p><button type="button" @click="resetCatalog">{{ t('清空筛选') }}</button></div>
          </div>
        </div>

        <div v-if="chosenServers.length" class="compare-tray" :aria-label="t('已选机型')">
          <div><strong>{{ t('已选') }} {{ chosenServers.length }} / 3</strong><span v-for="item in chosenServers" :key="item.id" class="compare-chip">{{ item.name }} <button :aria-label="t('移除 ') + item.name" @click="toggleCompare(item.id)">×</button></span></div>
          <button type="button" @click="chosen = []; showComparison = false">{{ t('清空') }}</button><button type="button" class="market-primary" :disabled="chosenServers.length < 2" @click="showComparison = true">{{ t('对比规格') }}</button>
        </div>

        <Teleport to="body">
          <div v-if="detail" class="modal-overlay" @click.self="detail = null"><section class="modal-content glass-card market-dialog" role="dialog" aria-modal="true" :aria-label="t('机型详情')" @keydown.esc="detail = null">
            <header class="market-heading"><h2>{{ detail.name }}</h2><button v-focus type="button" @click="detail = null">{{ t('关闭') }}</button></header>
            <p>{{ detail.description || t('暂无额外说明。提交申请前可向管理员确认机房和系统环境。') }}</p>
            <dl class="market-detail-grid"><div v-for="[label, format] in compareRows" :key="label"><dt>{{ label }}</dt><dd>{{ format(detail) }}</dd></div></dl>
            <p>{{ t('此处为月租参考价，提交时计算租期总价，审批后才占用库存。') }}</p>
            <button class="market-primary" type="button" @click="openApplyModal(detail); detail = null">{{ t('申请此机型') }}</button>
          </section></div>
          <div v-if="showComparison" class="modal-overlay" @click.self="showComparison = false"><section class="modal-content glass-card market-dialog compare-dialog" role="dialog" aria-modal="true" :aria-label="t('机型对比')" @keydown.esc="showComparison = false">
            <header class="market-heading"><h2>{{ t('机型对比') }}</h2><button v-focus type="button" @click="showComparison = false">{{ t('关闭') }}</button></header>
            <div class="compare-table"><table><thead><tr><th scope="col">{{ t('规格') }}</th><th v-for="item in chosenServers" :key="item.id" scope="col">{{ item.name }}</th></tr></thead>
              <tbody><tr v-for="[label, format] in compareRows" :key="label"><th scope="row">{{ label }}</th><td v-for="item in chosenServers" :key="item.id">{{ format(item) }}</td></tr></tbody>
            </table></div>
          </section></div>
        </Teleport>
      </section>

      <section v-if="clientTab === 'my_apps'" class="my-apps-container fade-in">
        <header class="studio-heading orders-heading"><h2>{{ t('我的节点记录') }}</h2><p>{{ t('在这里查看申请状态、交付信息和续租。') }}</p></header>
        <div class="tools-row">
          <label>{{ t('记录状态') }} <select :aria-label="t('记录状态')" v-model="myStatusFilter" class="flat-input glass-input" :disabled="busy" @change="changeMyStatus"><option value="">{{ t('全部') }}</option><option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option></select></label>
          <label>{{ t('租期') }} <select :aria-label="t('租期')" v-model="myRentFilter" class="flat-input glass-input" :disabled="busy" @change="changeMyRent"><option value="">{{ t('全部租期') }}</option><option value="due_soon">{{ t('30 天内到期') }}</option><option value="expired">{{ t('已到期未结单') }}</option></select></label>
          <button v-if="myStatusFilter || myRentFilter" type="button" class="cancel-btn" :disabled="busy" @click="resetMyFilters">{{ t('清空筛选') }}</button>
        </div>
        <div class="app-list" :aria-busy="busy">
          <div v-for="app in myApplications" :key="app.id" class="my-app-card glass-card">
            <div class="app-head">
              <h3 class="app-title">{{ app.server_name || t('已下架的节点') }}</h3>
              <span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span>
            </div>
            <dl class="order-facts">
              <div><dt>{{ t('申请方') }}</dt><dd>{{ app.customer_name }}</dd></div>
              <div><dt>{{ t('周期') }}</dt><dd>{{ monthsText(app.duration_months) }}</dd></div>
              <div><dt>{{ t('租金报价') }}</dt><dd>¥{{ app.quoted_total }}</dd></div>
              <div><dt>{{ t('工单') }}</dt><dd>#{{ app.id }}</dd></div>
            </dl>
            <p v-if="app.expires_at" class="lease-line">{{ t('到期：') }}{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></p>
            <div class="renew-actions" v-if="app.status === 'Approved' || app.renewal_count">
              <button v-if="app.expires_at && app.renewal_price_cents && !app.pending_renewal_id" class="cancel-btn" @click="openRenewal(app)" :disabled="busy">{{ t('申请续租') }}</button>
              <span v-if="app.pending_renewal_id" class="lease-tag due_soon">{{ t('续租待审批') }}</span>
              <button v-if="app.pending_renewal_id" class="cancel-btn" @click="withdrawRenewal(app.pending_renewal_id)" :disabled="busy">{{ t('撤回续租') }}</button>
            </div>
            <div v-if="renewalFor?.id === app.id" class="renew-panel">
              <h4>{{ t('申请续租') }}</h4>
              <div class="renew-fields"><label>{{ t('续租月数') }} <input :aria-label="t('续租月数')" type="number" min="1" max="12" step="1" v-model.number="renewalDraft.months"></label>
              <label>{{ t('续租备注') }} <textarea :aria-label="t('续租备注')" v-model.trim="renewalDraft.note" maxlength="500" rows="2" :placeholder="t('选填')"></textarea></label></div>
              <p>{{ t('当前到期：') }}{{ formatExpiry(renewalFor.expires_at) }}</p>
              <p>{{ t('续租月价 ¥') }}{{ money(renewalFor.renewal_price_cents) }}<span v-if="renewMonthsValid">{{ t('，预计合计 ¥') }}{{ money(renewalFor.renewal_price_cents * renewalDraft.months) }}</span></p>
              <p>{{ t('未到期从原到期日顺延；已到期从批准日重新起算。不在线扣款。') }}</p>
              <div class="renew-actions"><button class="submit-btn" @click="submitRenewal" :disabled="!renewMonthsValid || busy">{{ t('提交续租') }}</button><button class="cancel-btn" @click="renewalFor = null">{{ t('取消') }}</button></div>
            </div>
            <div class="order-card-actions"><button class="cancel-btn timeline-link" @click="openTimeline(app.id, app.server_name)">{{ t('查看工单时间线') }}</button>
            <button class="cancel-btn timeline-link" @click="openQuote(app)">{{ t('查看报价单') }}</button>
              <button v-if="app.status === 'Pending'" class="cancel-btn" @click="cancelApp(app.id)" :disabled="busy">{{ t('撤回申请') }}</button>
            </div>
            <p v-if="app.reason">{{ t('拒绝原因：') }}{{ app.reason }}</p>
            <div v-if="app.status === 'Approved' && app.assigned_info" class="success-info glass-input">
              <div class="success-title">{{ t('🎉 节点分配信息 (请妥善保管)') }}</div><pre>{{ app.assigned_info }}</pre>
            </div>
          </div>
          <div class="tools-row" v-if="myPage || myHasMore"><button class="cancel-btn" @click="loadMyApps(myPage - 1)" :disabled="!myPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: myPage + 1 }) }}</span><button class="cancel-btn" @click="loadMyApps(myPage + 1)" :disabled="!myHasMore || busy">{{ t('下一页') }}</button></div>
          <div v-if="!busy && myApplications.length === 0" class="empty-state" role="status"><span class="empty-icon">📭</span><p>{{ myStatusFilter || myRentFilter ? t('没有符合筛选的申请') : t('暂无申请记录') }}</p></div>
        </div>
      </section>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay">
        <div class="modal-content glass-card apply-dialog" role="dialog" aria-modal="true" aria-labelledby="apply-title" @keydown.esc="showModal = false; error = ''">
          <header class="apply-heading"><p class="market-eyebrow">{{ t('REQUEST / 租赁申请') }}</p><h3 class="modal-title" id="apply-title">{{ t('节点资源申请') }}</h3></header>
          <p v-if="error" class="message-error" role="alert">{{ error }}</p>
          <form class="apply-studio" novalidate @submit.prevent="submitApply">
            <div class="apply-layout">
              <div class="apply-fields">
                <h4>{{ t('申请资料') }}</h4>
            <div class="form-group"><label for="apply-name">{{ t('真实姓名/团队') }}</label><input v-focus id="apply-name" v-model="form.customer_name" autocomplete="name" class="flat-input glass-input" /></div>
            <div class="form-group"><label for="apply-contact">{{ t('联系方式') }}</label><input id="apply-contact" v-model="form.contact" class="flat-input glass-input" /></div>
            <div class="form-group"><label for="apply-months">{{ t('申请时长 (月)') }}</label><input id="apply-months" type="number" v-model.number="form.duration_months" min="1" max="36" class="flat-input glass-input" /></div>
            <div class="form-group apply-usage"><label for="apply-usage">{{ t('用途说明 (研究方向/环境需求)') }}</label><textarea id="apply-usage" v-model="form.usage_desc" rows="3" class="flat-input glass-input"></textarea></div>
              </div>
              <aside class="apply-summary">
                <h4>{{ t('机型与费用') }}</h4>
                <div class="apply-model"><strong>{{ selectedServer?.name }}</strong><span v-if="selectedServer">¥{{ formatMonthly(selectedServer.price_monthly) }} {{ t('/ 台 / 月') }}</span></div>
                <div class="apply-total"><span>{{ t('预计合计') }}</span><strong>{{ estimate ? '¥' + estimate : t('待填写租期') }}</strong></div>
                <p>{{ t('提交后由管理员审批，不在线扣款。') }}</p>
              </aside>
            </div>
            <footer class="studio-actions"><button type="button" class="cancel-btn" @click="showModal = false; error = ''">{{ t('取消') }}</button><button type="submit" class="submit-btn" :disabled="busy">{{ t('提交申请单') }}</button></footer>
          </form>
        </div>
      </div>
    </Teleport>

    <div v-if="currentUser && currentUser.role === 'admin'" class="admin-dashboard-layout content-layer">
      <nav class="admin-sidebar" :aria-label="t('后台导航')">
        <ul class="admin-menu">
          <li v-for="item in adminSections" :key="item.key">
            <button type="button" :class="{ active: adminTab === item.key }" :aria-current="adminTab === item.key ? 'page' : undefined" :disabled="busy" @click="switchAdminTab(item.key)">
              <span class="menu-icon" aria-hidden="true">{{ item.icon }}</span> {{ item.label }}
            </button>
          </li>
        </ul>
      </nav>
      
      <main class="admin-content">
        <div v-if="adminTab === 'dashboard'" class="dashboard-tab fade-in">
          <h2 class="page-title">{{ t('平台运营概览') }}</h2>
          <div class="stats-grid">
            <div class="stat-card total glass-card">
              <div class="stat-title">{{ t('总计工单') }}</div><div class="stat-value">{{ stats.total }}</div>
            </div>
            <div class="stat-card pending glass-card">
              <div class="stat-title">{{ t('待审批') }}</div><div class="stat-value">{{ stats.pending }}</div>
            </div>
            <div class="stat-card approved glass-card">
              <div class="stat-title">{{ t('已交付节点') }}</div><div class="stat-value">{{ stats.approved }}</div>
            </div>
          </div>
          <div class="tools-row">
            <button type="button" class="cancel-btn" :disabled="busy" @click="openPendingOrders">{{ t('查看待审批工单') }}</button>
            <button class="cancel-btn" :disabled="busy" @click="openRentQueue('due_soon')">{{ t('30 天内到期：') }}{{ stats.due_soon ?? 0 }}</button>
            <button class="cancel-btn" :disabled="busy" @click="openRentQueue('expired')">{{ t('已到期未结单：') }}{{ stats.expired ?? 0 }}</button>
            <button class="cancel-btn" @click="switchAdminTab('renewals')">{{ t('待审续租：') }}{{ stats.pending_renewals ?? 0 }}</button>
          </div>
          <p>{{ t('到期仅提示，不会自动回收资源或释放库存。') }}</p>
          <button class="cancel-btn" @click="downloadSummary" :disabled="busy">{{ t('下载运营汇总 CSV') }}</button>
        </div>

        <div v-if="adminTab === 'applications'" class="apps-tab fade-in">
          <h2 class="page-title">{{ t('资源调度与审批中心') }}</h2>
          <div class="tools-row"><label>{{ t('工单状态') }} <select :aria-label="t('工单状态')" v-model="statusFilter" class="flat-input glass-input" @change="changeStatusFilter"><option value="">{{ t('全部') }}</option><option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option></select></label><label>{{ t('租期') }} <select :aria-label="t('租期')" v-model="adminRentFilter" class="flat-input glass-input" @change="changeRentFilter"><option value="">{{ t('全部租期') }}</option><option value="due_soon">{{ t('30 天内到期') }}</option><option value="expired">{{ t('已到期未结单') }}</option></select></label></div>
          <div class="tools-row order-export">
            <label>{{ t('申请日期从') }} <input v-model="createdFrom" type="date" class="flat-input glass-input" :disabled="busy" :aria-invalid="invalidAdminDates" @change="loadAdminData()"></label>
            <label>{{ t('申请日期至') }} <input v-model="createdTo" type="date" class="flat-input glass-input" :disabled="busy" :aria-invalid="invalidAdminDates" @change="loadAdminData()"></label>
            <button type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(7)">{{ t('最近 7 天') }}</button>
            <button type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(30)">{{ t('最近 30 天') }}</button>
            <button v-if="createdFrom || createdTo" type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(0)">{{ t('清除日期') }}</button>
            <button type="button" class="cancel-btn" :disabled="busy || invalidAdminDates" @click="downloadOrders">{{ t('导出筛选工单 CSV') }}</button>
            <small>{{ t('日期按北京时间；导出符合筛选的所有页面，最多 5000 条。') }}</small>
          </div>
          <p v-if="invalidAdminDates" role="alert" class="message-error">{{ t('开始日期不能晚于结束日期') }}</p>
          <div v-if="!invalidAdminDates" class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>{{ t('申请方') }}</th><th>{{ t('需求机型') }}</th><th>{{ t('周期') }}</th><th>{{ t('当前状态') }}</th><th>{{ t('操作调度') }}</th></tr></thead>
              <tbody>
                <tr v-for="app in allApplications" :key="app.id">
                  <td><div class="user-name">{{ app.customer_name }}</div><div class="user-contact">{{ app.contact }}</div></td>
                  <td class="bold-text">{{ app.server_name || t('已下架节点') }}</td>
                  <td>{{ monthsText(app.duration_months) }}<br>¥{{ app.quoted_total }}<details><summary>{{ t('申请用途') }}</summary>{{ app.usage_desc }}</details></td>
                  <td><span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span><div v-if="app.expires_at" class="lease-line">{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></div></td>
                  <td class="action-cell">
                    <div v-if="app.status === 'Pending'" class="action-form">
                      <label :for="'handover-' + app.id" class="handover-label">{{ t('交付说明') }}</label>
                      <textarea :id="'handover-' + app.id" rows="3" v-model="approvalDrafts[app.id]" :placeholder="t('填写节点标识及交接方式。不要填写密码或密钥。')" class="flat-input small-input glass-input"></textarea>
                      <div class="action-buttons">
                        <button class="btn-pass" :disabled="busy" @click="approveApp(app.id, approvalDrafts[app.id])">{{ t('开通交付') }}</button>
                        <button class="btn-reject" :disabled="busy" @click="rejectApp(app.id)">{{ t('驳回') }}</button>
                      </div>
                    </div>
                    <div v-else class="action-finished">
                      <span v-if="app.reason">{{ app.reason }}</span>
                      <button v-if="app.status === 'Approved'" class="btn-reject" :disabled="busy" @click="completeApp(app.id)">{{ t('确认回收并结单') }}</button>
                    </div>
                    <button class="btn-edit" @click="openTimeline(app.id, app.server_name)">{{ t('查看工单时间线') }}</button>
                    <button class="btn-edit" @click="openQuote(app)">{{ t('查看报价单') }}</button>
                  </td>
                </tr>
                <tr v-if="!allApplications.length"><td colspan="5">{{ t('暂无工单') }}</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="!invalidAdminDates && (adminPage || allApplications.length === pageSize)"><button class="cancel-btn" @click="loadAdminData(adminPage - 1)" :disabled="!adminPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: adminPage + 1 }) }}</span><button class="cancel-btn" @click="loadAdminData(adminPage + 1)" :disabled="allApplications.length < pageSize || busy">{{ t('下一页') }}</button></div>
        </div>

        <div v-if="adminTab === 'renewals'" class="apps-tab fade-in">
          <h2 class="page-title">{{ t('续租审批') }}</h2>
          <p>{{ t('批准只延长现有租期，同一台机器不会再扣一份库存。') }}</p>
          <div class="tools-row"><label>{{ t('续租状态') }} <select :aria-label="t('续租状态')" class="flat-input glass-input" v-model="renewalStatusFilter" @change="loadRenewalQueue()"><option value="Pending">{{ t('待审批') }}</option><option value="Approved">{{ t('已批准') }}</option><option value="Rejected">{{ t('已拒绝') }}</option><option value="Cancelled">{{ t('已撤回') }}</option></select></label></div>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>{{ t('申请') }}</th><th>{{ t('续租报价') }}</th><th>{{ t('租期') }}</th><th>{{ t('处理') }}</th></tr></thead>
              <tbody>
                <tr v-for="entry in renewalQueue" :key="entry.id">
                  <td><strong>{{ entry.server_name }}</strong><br>{{ entry.customer_name }} {{ t('· 原工单 #') }}{{ entry.application_id }}<p v-if="entry.note">{{ entry.note }}</p></td>
                  <td>{{ entry.months }} {{ t('个月 · ¥') }}{{ entry.quoted_total }}<br><small>{{ t('申请时锁定 ¥') }}{{ money(entry.price_cents) }}{{ t('/月') }}</small></td>
                  <td>{{ t('申请时到期：') }}{{ formatExpiry(entry.base_expires_at) }}<br><span v-if="entry.new_expires_at">{{ t('新到期：') }}{{ formatExpiry(entry.new_expires_at) }}</span></td>
                  <td><div v-if="entry.status === 'Pending'" class="renew-actions">
                    <button class="btn-pass" :disabled="busy" @click="approveRenewal(entry.id)">{{ t('批准续租') }}</button>
                    <button class="btn-reject" :disabled="busy" @click="rejectRenewal(entry.id)">{{ t('拒绝续租') }}</button>
                  </div>
                  <span v-else>{{ entry.status === 'Approved' ? t('已批准') : labels[entry.status] }}<span v-if="entry.decided_by_username"> · {{ entry.decided_by_username }}</span><span v-if="entry.reason"> · {{ entry.reason }}</span></span>
                  <div><button class="btn-edit" @click="openTimeline(entry.application_id, entry.server_name)">{{ t('查看工单时间线') }}</button></div></td>
                </tr>
                <tr v-if="!renewalQueue.length"><td colspan="4">{{ t('暂无续租申请') }}</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="renewalPage || renewalQueue.length === pageSize"><button class="cancel-btn" @click="loadRenewalQueue(renewalPage - 1)" :disabled="!renewalPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: renewalPage + 1 }) }}</span><button class="cancel-btn" @click="loadRenewalQueue(renewalPage + 1)" :disabled="renewalQueue.length < pageSize || busy">{{ t('下一页') }}</button></div>
        </div>

        <div v-if="adminTab === 'products'" class="add-product-tab fade-in">
          <div class="flex-header"><h2 class="page-title">{{ t('算力节点库管理') }}</h2><button class="submit-btn" @click="openServerModal(null)">{{ t('+ 发布新节点') }}</button></div>
          <div class="table-container glass-card">
            <table class="data-table">
              <thead><tr><th>{{ t('商品名称') }}</th><th>{{ t('核心配置 (CPU/GPU)') }}</th><th>{{ t('价格') }}</th><th>{{ t('操作') }}</th></tr></thead>
              <tbody>
                <tr v-for="server in servers" :key="server.id">
                  <td class="bold-text">{{ server.name }}</td>
                  <td><div style="font-size: 13px; color: #4b5563;">{{ server.cpu }}</div><div style="font-size: 13px; color: #4f46e5; font-weight: bold;" v-if="server.gpu">{{ server.gpu }}</div></td>
                  <td style="color: #111827; font-weight: bold;">¥ {{ server.price_monthly }}{{ t('/月') }}<br>{{ t('可交付') }} {{ server.available }} / {{ server.stock }} {{ t('台') }}</td>
                  <td><button class="btn-edit" @click="openServerModal(server)">{{ t('编辑') }}</button><button class="btn-reject" style="margin-left:8px;" @click="toggleServer(server)">{{ server.active ? t('下架') : t('上架') }}</button></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div v-if="adminTab === 'settings'" class="settings-tab fade-in">
          <h2 class="page-title">{{ t('平台客制化与安全设置') }}</h2>
          <div class="settings-layout">
            <form class="form-card studio-card glass-card" @submit.prevent="saveSettings">
              <header class="studio-heading">
                <h3>{{ t('平台与门户文案') }}</h3><p>{{ t('这些内容显示在客户登录页和门户首页。') }}</p>
              </header>
              <fieldset class="form-section">
  <legend>{{ t('平台标识') }}</legend>
  <p class="form-hint">{{ t('设置主标题及页脚署名。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="settings-name">{{ t('系统显示名称 (Logo文案)') }}</label><input id="settings-name" v-model="editSettings.platform_name"  class="flat-input glass-input"></div>
    <div class="form-group"><label for="settings-copyright">{{ t('底部公司版权声明 (Trademark)') }}</label><input id="settings-copyright" v-model="editSettings.copyright"  class="flat-input glass-input"></div></div>
</fieldset>
              <fieldset class="form-section">
  <legend>{{ t('门户介绍') }}</legend>
  <p class="form-hint">{{ t('留空时使用默认文案。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="settings-intro">{{ t('官网门户：公司介绍文案') }}</label><textarea id="settings-intro" v-model="editSettings.company_intro" rows="4" class="flat-input glass-input"></textarea></div>
    <div class="form-group"><label for="settings-advantages">{{ t('官网门户：企业与技术优势文案') }}</label><textarea id="settings-advantages" v-model="editSettings.enterprise_desc" rows="4" class="flat-input glass-input"></textarea></div>
    <div class="form-group field-wide"><label for="settings-contact">{{ t('官网门户：联系方式与通道') }}</label><textarea id="settings-contact" v-model="editSettings.contact_info" rows="3" class="flat-input glass-input"></textarea></div></div>
</fieldset>
              <footer class="studio-actions"><button class="submit-btn" type="submit" :disabled="busy">{{ t('保存并发布配置') }}</button></footer>
            </form>
            <form class="form-card studio-card glass-card" @submit.prevent="changePassword">
              <header class="studio-heading">
                <h3>{{ t('账号安全') }}</h3><p>{{ t('修改密码后需要重新登录。') }}</p>
              </header>
              <div class="field-stack">
                <div class="form-group"><label for="password-current">{{ t('原管理员密码') }}</label><input id="password-current" v-model="pwdForm.old_password" type="password" autocomplete="current-password" class="flat-input glass-input"></div>
                <div class="form-group"><label for="password-new">{{ t('新密码') }}</label><input id="password-new" v-model="pwdForm.new_password" type="password" autocomplete="new-password" aria-describedby="password-hint" class="flat-input glass-input"></div>
                <p id="password-hint" class="form-hint">{{ t('新密码至少 10 位。') }}</p>
                <div class="form-group"><label for="password-confirm">{{ t('确认新密码') }}</label><input id="password-confirm" v-model="pwdForm.confirm_password" type="password" autocomplete="new-password" class="flat-input glass-input"></div>
              </div>
              <footer class="studio-actions"><button class="submit-btn" type="submit" :disabled="busy">{{ t('立即修改密码') }}</button></footer>
            </form>
          </div>
        </div>

      </main>
    </div>
    
    <Teleport to="body">
      <div v-if="showServerAdminModal" class="modal-overlay">
        <section class="modal-content glass-card studio-dialog server-editor" role="dialog" aria-modal="true" aria-labelledby="server-editor-title" @keydown.esc="showServerAdminModal = false; error = ''">
          <header class="studio-heading dialog-heading">
            <div><h3 id="server-editor-title">{{ isEditingServer ? t('编辑节点配置') : t('发布新算力节点') }}</h3><p>{{ t('先填写机型和配置，再设置月租和库存。') }}</p></div>
            <button type="button" class="cancel-btn icon-close" :aria-label="t('关闭')" @click="showServerAdminModal = false; error = ''">×</button>
          </header>
          <form class="studio-body" novalidate @submit.prevent="saveServer">
            <p v-if="error" class="message-error" role="alert">{{ error }}</p>
            <fieldset class="form-section">
  <legend>{{ t('基本信息') }}</legend>
  <p class="form-hint">{{ t('用于租赁大厅的机型卡片。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-name">{{ t('商品名称') }}</label><input id="server-name" v-model="newServer.name" v-focus maxlength="100" class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-region">{{ t('机房地区') }}</label><input id="server-region" v-model.trim="newServer.region" maxlength="60" class="flat-input glass-input"></div>
    <div class="form-group field-wide"><label for="server-description">{{ t('机型说明') }}</label><textarea id="server-description" v-model.trim="newServer.description" rows="2" maxlength="1000" class="flat-input glass-input"></textarea></div></div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('计算与存储') }}</legend>
  <p class="form-hint">{{ t('没有独立 GPU 的机型可留空 GPU 相关字段。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-cpu">{{ t('CPU 配置') }}</label><input id="server-cpu" v-model="newServer.cpu"  class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-memory">{{ t('系统内存') }}</label><input id="server-memory" v-model="newServer.memory"  class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-storage">{{ t('存储规格') }}</label><input id="server-storage" v-model.trim="newServer.storage" maxlength="100" class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-gpu">{{ t('GPU 配置 (可选)') }}</label><input id="server-gpu" v-model="newServer.gpu"  class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-gpu-count">{{ t('GPU 卡数（可选）') }}</label><input id="server-gpu-count" v-model.number="newServer.gpu_count" type="number" min="1" max="32" class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-vram">{{ t('单卡显存（GB，可选）') }}</label><input id="server-vram" v-model.number="newServer.vram_gb" type="number" min="1" max="2048" class="flat-input glass-input"></div></div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('网络与防护') }}</legend>
  <p class="form-hint">{{ t('填写节点带宽及可提供的防护。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-bandwidth">{{ t('网络带宽') }}</label><input id="server-bandwidth" v-model="newServer.bandwidth"  class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-defense">{{ t('防御能力') }}</label><input id="server-defense" v-model="newServer.defense"  class="flat-input glass-input"></div></div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('报价与库存') }}</legend>
  <p class="form-hint">{{ t('价格按整台节点每月计算。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-price">{{ t('月付价格 (¥)') }}</label><input id="server-price" v-model="newServer.price_monthly" type="number" step="0.01" min="0.01" class="flat-input glass-input"></div>
    <div class="form-group"><label for="server-stock">{{ t('总库存（台）') }}</label><input id="server-stock" v-model.number="newServer.stock" type="number" min="1" max="10000" class="flat-input glass-input"></div></div>
</fieldset>
            <footer class="studio-actions">
              <button type="button" class="cancel-btn" @click="showServerAdminModal = false; error = ''">{{ t('取消') }}</button>
              <button type="submit" class="submit-btn" :disabled="busy">{{ isEditingServer ? t('保存修改') : t('确认发布') }}</button>
            </footer>
          </form>
        </section>
      </div>
    </Teleport>

    <Teleport to="body">
      <OrderTimeline v-if="timeline" :order="timeline" :events="timeline.events" :page="timeline.page"
        :loading="timeline.loading" :error="timeline.error" :more="timeline.more"
        @close="timeline = null" @page="loadTimelinePage" />
      <OrderQuote v-if="quoteOrder" :order="quoteOrder" @close="quoteOrder = null" />
      <CustomerNotices v-if="inboxOpen" :items="noticeItems" :loading="noticeLoading" :error="noticeError" :saving="noticeSaving"
        @close="inboxOpen = false" @refresh="refreshNotices" @read="markNoticeRead" @order="viewNoticeOrder" />
    </Teleport>

    <footer class="app-footer glass-panel-bottom" v-if="globalSettings.copyright">
      {{ globalSettings.copyright }}
    </footer>
  </div>
</template>

<script setup>
import { recentBeijingDates } from './beijingDates.mjs'
import { t, monthsText, language, setLanguage, serviceMessage } from './i18n.js'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import OrderTimeline from './OrderTimeline.vue'
import OrderQuote from './OrderQuote.vue'
import CustomerNotices from './CustomerNotices.vue'
import { catalogResults, emptyCatalogFilters } from './catalog.js'

const vFocus = { mounted: element => element.focus({ preventScroll: true }) }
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
const timeline = ref(null)
const quoteOrder = ref(null)
const inboxOpen = ref(false)
const noticeItems = ref([])
const noticeUnread = ref(0)
const noticeLoading = ref(false)
const noticeSaving = ref(false)
const noticeError = ref('')
let noticeSession = 0
const timelinePageSize = 20
const renewalQueue = ref([])
const renewalStatusFilter = ref('Pending')
const renewalPage = ref(0)
const monthlyFormatter = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 0 })
const monthlyWithCents = new Intl.NumberFormat('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const formatMonthly = value => (Number.isInteger(Number(value)) ? monthlyFormatter : monthlyWithCents).format(value)
const money = cents => (cents / 100).toFixed(2)
const showServerAdminModal = ref(false)
const isEditingServer = ref(false)
const editingServerId = ref(null)
const blankServer = () => ({ name: '', cpu: '', gpu: '', memory: '', bandwidth: '', defense: '', price_monthly: '', stock: 1, region: '', storage: '', gpu_count: '', vram_gb: '', description: '' })
const newServer = ref(blankServer())
const globalSettings = ref({ platform_name: '算力租赁管理平台', copyright: '', bg_image: '', company_intro: '', enterprise_desc: '', contact_info: '' })
const platformTitle = computed(() => ['算力租赁管理平台','算力租赁平台 · 演示'].includes(globalSettings.value.platform_name)
  ? t(globalSettings.value.platform_name) : globalSettings.value.platform_name)
const changeLanguage = event => {
  setLanguage(event.target.value)
  error.value = ''; notice.value = ''; noticeError.value = ''
}
const editSettings = ref({ ...globalSettings.value })
const pwdForm = ref({ old_password: '', new_password: '', confirm_password: '' })
const catalog = ref(emptyCatalogFilters())
const chosen = ref([])
const detail = ref(null)
const showComparison = ref(false)
const statusFilter = ref('')
const createdFrom = ref('')
const createdTo = ref('')
const invalidAdminDates = computed(() => Boolean(createdFrom.value && createdTo.value && createdFrom.value > createdTo.value))
const myRentFilter = ref('')
const myStatusFilter = ref('')
const myHasMore = ref(false)
const adminRentFilter = ref('')
const adminSections = computed(() => [
  {key:'dashboard', icon:'📊', label:t('数据看板')},
  {key:'applications', icon:'📋', label:t('工单审批')},
  {key:'renewals', icon:'🗓', label:t('续租审批')},
  {key:'products', icon:'📦', label:t('节点商品管理')},
  {key:'settings', icon:'⚙️', label:t('平台客制化')},
])
const myPage = ref(0)
const adminPage = ref(0)
const pageSize = 25
const busy = ref(false)
const notice = ref('')
const error = ref('')
const labels = computed(() => ({ Pending: t('待审批'), Approved: t('已交付'), Rejected: t('已拒绝'), Cancelled: t('已撤回'), Completed: t('已结单') }))
const leaseLabels = computed(() => ({ active: t('租期内'), due_soon: t('即将到期'), expired: t('已到期') }))
const formatExpiry = value => new Date(value).toLocaleString(language.value, { hour12: false })
const favoriteIds = ref([])
const onlyFavorites = ref(false)
const favoriteKey = computed(() => {
  const user = currentUser.value
  return user?.role === 'user' && Number.isSafeInteger(user.id)
    ? 'rental.favorites.v1:' + user.id + ':' + user.username : ''
})
watch(favoriteKey, key => {
  onlyFavorites.value = false
  try {
    const saved = key ? JSON.parse(localStorage.getItem(key)) : null
    favoriteIds.value = Array.isArray(saved)
      ? [...new Set(saved.filter(id => Number.isSafeInteger(id) && id > 0))] : []
  } catch { favoriteIds.value = [] }
}, {immediate:true, flush:'sync'})
const toggleFavorite = id => {
  if (!favoriteKey.value) return
  favoriteIds.value = favoriteIds.value.includes(id) ? favoriteIds.value.filter(item => item !== id) : [...favoriteIds.value, id]
  try { localStorage.setItem(favoriteKey.value, JSON.stringify(favoriteIds.value)) } catch { /* memory fallback */ }
}
const filteredServers = computed(() => catalogResults(
  onlyFavorites.value ? servers.value.filter(item => favoriteIds.value.includes(item.id)) : servers.value,
  catalog.value,
))
const availableModels = computed(() => servers.value.filter(item => item.available > 0).length)
const regions = computed(() => [...new Set(servers.value.map(item => item.region).filter(Boolean))].sort((a,b) => a.localeCompare(b,language.value)))
const resetCatalog = () => { catalog.value = emptyCatalogFilters(); onlyFavorites.value = false }
const chosenServers = computed(() => chosen.value.map(id => servers.value.find(item => item.id === id)).filter(Boolean))
const toggleCompare = (id) => {
  if (chosen.value.includes(id)) chosen.value = chosen.value.filter(item => item !== id)
  else if (chosen.value.length < 3) chosen.value = [...chosen.value, id]
}
const gpuLabel = item => item.gpu?.trim() ? (item.gpu_count ? item.gpu_count + ' × ' : '') + item.gpu : t('无独立 GPU')
const vramLabel = item => item.gpu?.trim() ? (item.vram_gb ? item.vram_gb + t(' GB / 卡') : t('待确认')) : t('不适用')
const compareRows = computed(() => [
  ['GPU', gpuLabel], [t('单卡显存'), vramLabel], ['CPU', i => i.cpu], [t('内存'), i => i.memory],
  [t('存储'), i => i.storage || t('待确认')], [t('网络'), i => i.bandwidth], [t('地区'), i => i.region || t('待确认')],
  [t('库存'), i => i.available ? i.available + t(' 台可交付') : t('候补')], [t('月租'), i => '¥' + i.price_monthly + t(' / 台')],
 ])
const estimate = computed(() => {
  const months = Number(form.value.duration_months)
  return selectedServer.value && Number.isInteger(months) && months >= 1 && months <= 36
    ? (selectedServer.value.price_cents * months / 100).toFixed(2) : ''
})

const clearSession = () => {
  sessionStorage.removeItem('rental.session')
  currentUser.value = null
  noticeSession++
  inboxOpen.value = false; noticeItems.value = []; noticeUnread.value = 0
  noticeLoading.value = false; noticeSaving.value = false; noticeError.value = ''
  servers.value = []
  chosen.value = []; detail.value = null; showComparison.value = false; resetCatalog()
  myApplications.value = []
  allApplications.value = []
  approvalDrafts.value = {}
  renewalFor.value = null; timeline.value = null; quoteOrder.value = null; renewalQueue.value = []; renewalStatusFilter.value = 'Pending'; renewalPage.value = 0
  notice.value = ''
  error.value = ''
  authForm.value = { username: '', password: '' }
  showModal.value = false
  showServerAdminModal.value = false
  selectedServer.value = null
  form.value = blankApply()
  myPage.value = 0
  adminPage.value = 0
  statusFilter.value = ''; createdFrom.value = ''; createdTo.value = ''
  myRentFilter.value = ''; myStatusFilter.value = ''; myHasMore.value = false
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
    const detail = serviceMessage(data.detail, response.status === 422 ? '请检查输入格式、长度和数值范围。' : '请求未成功，请稍后重试。')
    throw new Error(detail)
  }
  return data
}

const run = async (work) => {
  if (busy.value) return
  busy.value = true
  error.value = ''
  notice.value = ''
  try { await work() } catch (e) { error.value = e instanceof TypeError ? t('无法连接服务，请稍后再试。') : e.message }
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
  const query = new URLSearchParams({ limit: pageSize + 1, offset: page * pageSize })
  if (myRentFilter.value) query.set('rental_window', myRentFilter.value)
  if (myStatusFilter.value) query.set('status', myStatusFilter.value)
  const entries = await api('/me/applications?' + query)
  if (!entries.length && page > 0) return fetchMyData(page - 1)
  myApplications.value = entries.slice(0, pageSize)
  myHasMore.value = entries.length > pageSize
  myPage.value = page
}
const loadMyApps = (page = 0) => run(() => fetchMyData(page))
const changeMyStatus = () => {
  if (myStatusFilter.value && myStatusFilter.value !== 'Approved') myRentFilter.value = ''
  loadMyApps()
}
const changeMyRent = () => {
  if (myRentFilter.value) myStatusFilter.value = 'Approved'
  loadMyApps()
}
const resetMyFilters = () => {
  myStatusFilter.value = ''; myRentFilter.value = ''
  loadMyApps()
}
const adminOrderQuery = () => {
  const query = new URLSearchParams()
  if (createdFrom.value) query.set('created_from', createdFrom.value)
  if (createdTo.value) query.set('created_to', createdTo.value)
  if (statusFilter.value) query.set('status', statusFilter.value)
  if (adminRentFilter.value) query.set('rental_window', adminRentFilter.value)
  return query
}
const fetchAdminData = async (page = 0) => {
  const query = adminOrderQuery()
  query.set('limit', pageSize)
  query.set('offset', page * pageSize)
  const [summary, entries] = await Promise.all([api('/admin/stats'), api('/admin/applications?' + query)])
  stats.value = summary
  allApplications.value = entries
  adminPage.value = page
}
const loadAdminData = (page = 0) => {
  if (!invalidAdminDates.value) return run(() => fetchAdminData(page))
}
const setAdminDates = days => {
  const dates = days ? recentBeijingDates(days) : {from:'', to:''}
  createdFrom.value = dates.from
  createdTo.value = dates.to
  loadAdminData()
}
const changeStatusFilter = () => {
  if (statusFilter.value !== 'Approved') adminRentFilter.value = ''
  loadAdminData()
}
const changeRentFilter = () => {
  if (adminRentFilter.value) statusFilter.value = 'Approved'
  loadAdminData()
}
const openPendingOrders = () => {
  adminTab.value = 'applications'
  createdFrom.value = ''; createdTo.value = ''; adminRentFilter.value = ''
  statusFilter.value = 'Pending'
  loadAdminData()
}
const openRentQueue = window => {
  adminTab.value = 'applications'
  createdFrom.value = ''; createdTo.value = ''
  adminRentFilter.value = window
  changeRentFilter()
}
const handleAuth = () => run(async () => {
  if (!/^[a-zA-Z0-9_.-]{3,50}$/.test(authForm.value.username.trim())) throw new Error(t('用户名需为 3–50 位字母、数字、点、下划线或短横线。'))
  if (!authForm.value.password || (!isLoginMode.value && authForm.value.password.length < 10)) throw new Error(t('请输入密码；新账号密码至少 10 位。'))
  const data = await api(isLoginMode.value ? '/login' : '/register', { method: 'POST', body: authForm.value })
  authForm.value.password = ''
  if (!isLoginMode.value) { isLoginMode.value = true; notice.value = t('注册成功，请登录。'); return }
  sessionStorage.setItem('rental.session', data.access_token)
  currentUser.value = data.user
  clientTab.value = 'portal'
  adminTab.value = 'dashboard'
  if (data.user.role === 'admin') await fetchAdminData()
  else await refreshNotices()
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
  myRentFilter.value = ''; myStatusFilter.value = ''
  await fetchMyData()
  notice.value = t('申请已提交，报价已保留，管理员审批后才会占用库存。')
})
const cancelApp = (id) => {
  if (!confirm(t('撤回这条待审批申请？'))) return
  run(async () => { await api('/me/applications/' + id + '/cancel', { method: 'POST' }); await fetchMyData(myPage.value); notice.value = t('申请已撤回。') })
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
  notice.value = t('工单已更新。')
})
const approveApp = (id, info) => decide(id, { status: 'Approved', assigned_info: (info || '').trim() })
const rejectApp = (id) => {
  const reason = prompt(t('请填写让申请人看到的拒绝原因'))
  if (reason?.trim()) decide(id, { status: 'Rejected', reason: reason.trim() })
}
const completeApp = (id) => {
  if (confirm(t('请先确认实际资源已回收。结单后库存会释放，交付说明会清除。'))) decide(id, { status: 'Completed' })
}
const loadTimelinePage = async (page) => {
  const state = timeline.value
  if (!state || state.loading || !Number.isInteger(page) || page < 0) return
  state.loading = true
  state.error = ''
  state.page = page
  try {
    const q = new URLSearchParams({ limit: timelinePageSize, offset: page * timelinePageSize })
    const data = await api('/' + state.scope + '/applications/' + state.id + '/timeline?' + q)
    if (timeline.value !== state) return
    state.events = data.events
    state.more = data.has_more
  } catch (e) {
    if (timeline.value !== state) return
    state.error = e instanceof TypeError ? t('无法连接服务，请稍后再试。') : e.message
  } finally {
    if (timeline.value === state) state.loading = false
  }
}
// Keep only application snapshot fields in the print preview. No catalog or billing request.
const openQuote = ({ id, server_name, price_cents, duration_months, quoted_total, created_at, hardware_snapshot }) => {
  quoteOrder.value = { id, server_name, price_cents, duration_months, quoted_total, created_at, hardware_snapshot }
}
const refreshNotices = async () => {
  if (currentUser.value?.role !== 'user' || noticeLoading.value) return
  const session = noticeSession
  noticeLoading.value = true
  noticeError.value = ''
  try {
    const data = await api('/me/notices')
    if (session !== noticeSession) return
    noticeItems.value = data.items
    noticeUnread.value = data.unread
  } catch (e) {
    if (session === noticeSession) noticeError.value = e instanceof TypeError ? t('无法读取通知，请重试。') : e.message
  } finally {
    if (session === noticeSession) noticeLoading.value = false
  }
}
const openNotices = () => { inboxOpen.value = true; refreshNotices() }
const markNoticeRead = async n => {
  if (noticeSaving.value || noticeLoading.value || n.read_at) return
  const session = noticeSession
  noticeSaving.value = true
  noticeError.value = ''
  try {
    await api('/me/notices/' + n.source + '/' + n.event_id + '/read', { method: 'POST' })
    if (session === noticeSession) await refreshNotices()
  } catch (e) {
    if (session === noticeSession) noticeError.value = e instanceof TypeError ? t('标记失败，请重试。') : e.message
  } finally {
    if (session === noticeSession) noticeSaving.value = false
  }
}
const viewNoticeOrder = async n => {
  inboxOpen.value = false
  await nextTick()
  if (currentUser.value?.role === 'user') openTimeline(n.application_id, n.server_name)
}
const openTimeline = (id, name) => {
  const scope = currentUser.value?.role === 'admin' ? 'admin' : 'me'
  timeline.value = { id, name, scope, events: [], page: 0, loading: false, error: '', more: false }
  loadTimelinePage(0)
}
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
  notice.value = t('节点配置已保存。')
})
const toggleServer = (server) => {
  if (server.active && !confirm(t('下架后不能提交新申请或交付已有待审批申请。历史记录会保留，确定下架？'))) return
  run(async () => {
    await api('/admin/servers/' + server.id + '/availability?active=' + !server.active, { method: 'PUT' })
    await fetchServerData(); notice.value = server.active ? t('节点已下架。') : t('节点已重新上架。')
  })
}
const openRenewal = app => { renewalFor.value = app; renewalDraft.value = { months: 1, note: '' } }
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
  notice.value = t('续租申请已提交，等待管理员审批。')
})
const withdrawRenewal = renewal => {
  if (!confirm(t('撤回这笔续租申请？原订单仍有效。'))) return
  run(async () => {
    await api('/me/renewals/' + renewal + '/cancel', { method:'POST' })
    await fetchMyData(myPage.value)
    notice.value = t('续租已撤回，原租期不变。')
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
  notice.value = data.status === 'Approved' ? t('续租已批准，原租期已更新。') : t('续租已拒绝，原租期不变。')
})
const approveRenewal = id => {
  if (confirm(t('批准后会延长原租期，不会增加库存占用。确认批准？'))) changeRenewal(id, {status:'Approved'})
}
const rejectRenewal = id => {
  const reason = prompt(t('请填写拒绝续租的原因'))
  if (reason?.trim()) changeRenewal(id, {status:'Rejected', reason:reason.trim()})
}
const downloadCsv = async (path, filename) => {
  const token = sessionStorage.getItem('rental.session')
  const response = await fetch('/api' + path, { headers: { Authorization: 'Bearer ' + token } })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    if (response.status === 401) clearSession()
    throw new Error(serviceMessage(data.detail, '无法下载 CSV，请稍后重试。'))
  }
  const link = document.createElement('a')
  const url = URL.createObjectURL(await response.blob())
  link.href = url
  link.download = filename
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
const downloadOrders = () => run(async () => {
  await downloadCsv('/admin/applications/export.csv?' + adminOrderQuery(), 'rental-orders.csv')
  notice.value = t('工单明细已生成。')
})
const downloadSummary = () => run(async () => {
  await downloadCsv('/admin/reports/summary.csv', 'rental-summary.csv')
  notice.value = t('运营汇总已生成。')
})
const saveSettings = () => run(async () => {
  const { id, ...body } = editSettings.value
  await api('/admin/settings', { method: 'PUT', body })
  await fetchGlobalSettings()
  notice.value = t('平台配置已更新。')
})
const changePassword = () => run(async () => {
  const { old_password, new_password, confirm_password } = pwdForm.value
  if (new_password !== confirm_password) throw new Error(t('两次输入的新密码不一致。'))
  if (new_password.length < 10) throw new Error(t('新密码至少 10 位。'))
  await api('/me/password', { method: 'PUT', body: { old_password, new_password } })
  clearSession()
  notice.value = t('密码已更新，请重新登录。')
})
onMounted(() => run(async () => {
  await fetchGlobalSettings()
  if (sessionStorage.getItem('rental.session')) {
    currentUser.value = await api('/me')
    if (currentUser.value?.role === 'user') await refreshNotices()
    if (currentUser.value?.role === 'admin') await fetchAdminData()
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
.admin-menu li { margin: 8px 16px; }
.admin-menu button { width: 100%; padding: 12px 16px; border: 0; border-radius: 12px; background: transparent; color: #4b5563; font: inherit; font-weight: 600; display: flex; align-items: center; gap: 10px; cursor: pointer; text-align: left; }
.admin-menu button:disabled { cursor: wait; }
.admin-menu button:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.admin-menu button:not(:disabled):hover { background: #f1f5f9; }
.admin-menu button.active { background: #eef2ff; color: #4338ca; }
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
</style>

<style scoped src="./console.css"></style>

<style scoped src="./forms.css"></style>
