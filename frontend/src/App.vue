<template>
  <div class="app-wrapper">
    <header class="top-nav">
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
    <div v-if="(error || notice) && !showModal && !showServerAdminModal && !handoverOrder && !orderDecision && !renewalDecision && !withdrawal" :class="['message', { 'message-error': error }]" :role="error ? 'alert' : 'status'">{{ error || notice }}</div>

    <div v-if="!currentUser" class="auth-wrapper">
      <section class="auth-intro" aria-labelledby="signin-intro">
        <div class="auth-art" aria-hidden="true"><span></span><span></span><span></span></div>
        <p class="market-eyebrow">RENTAL SYSTEM / COMPUTE</p>
        <h1 id="signin-intro">{{ t('找到合适的算力') }}</h1>
        <p class="hero-subtitle">{{ t('从选择机型到交付续租，一个工作台就够了。') }}</p>
      </section>
      <form class="auth-box" @submit.prevent="handleAuth">
        <div class="auth-header">
          <h2>{{ isLoginMode ? t('欢迎回来') : t('创建账号') }}</h2>
          <p class="auth-subtitle">{{ isLoginMode ? t('请登录') + platformTitle : t('注册即可申请高性能计算节点') }}</p>
        </div>

        <div class="form-group">
          <label for="auth-user">{{ t('账号') }}</label><input id="auth-user" autocomplete="username" v-model="authForm.username" :placeholder="t('请输入用户名')" class="flat-input" />
        </div>
        <div class="form-group">
          <label for="auth-password">{{ t('密码') }}</label><input id="auth-password" :autocomplete="isLoginMode ? 'current-password' : 'new-password'" type="password" v-model="authForm.password" :placeholder="t('请输入密码')" class="flat-input" />
        </div>

        <button type="submit" class="submit-btn full-width" :disabled="busy">{{ isLoginMode ? t('登 录') : t('立 即 注 册') }}</button>
        <button type="button" class="toggle-text" @click="isLoginMode = !isLoginMode; error = ''">{{ isLoginMode ? t('没有账号？点击注册 ➔') : t('已有账号？返回登录 ➔') }}</button>
      </form>
    </div>

    <div v-if="currentUser && currentUser.role === 'user'" class="client-view">
      <nav class="client-tabs" :aria-label="t('客户导航')">
        <button :class="['tab-btn', { active: clientTab === 'portal' }]" :aria-current="clientTab === 'portal' ? 'page' : undefined" @click="clientTab = 'portal'">{{ t('门户首页') }}</button>
        <button :class="['tab-btn', { active: clientTab === 'market' }]" :aria-current="clientTab === 'market' ? 'page' : undefined" @click="clientTab = 'market'; fetchServers()">{{ t('租赁大厅') }}</button>
        <button :class="['tab-btn', { active: clientTab === 'my_apps' }]" :aria-current="clientTab === 'my_apps' ? 'page' : undefined" @click="loadMyApps(); clientTab = 'my_apps'">{{ t('我的节点记录') }}</button>
      </nav>

      <div v-if="clientTab === 'portal'" class="portal-container">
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
          <div class="portal-info-card">
            <h3 class="card-inner-title">{{ t('公司介绍') }}</h3>
            <p class="multiline-text">{{ globalSettings.company_intro || t('在租赁大厅查看各机型规格、库存与月付参考价。') }}</p>
          </div>
          <div class="portal-info-card">
            <h3 class="card-inner-title">{{ t('企业与技术优势') }}</h3>
            <p class="multiline-text">{{ globalSettings.enterprise_desc || t('提交申请后可在「我的节点记录」跟进审批和交付。') }}</p>
          </div>
        </div>

        <div class="portal-contact-banner">
          <h3 class="card-inner-title">{{ t('联系我们 / 服务通道') }}</h3>
          <p class="multiline-text contact-text">{{ globalSettings.contact_info || t('请联系部署本平台的管理员。') }}</p>
        </div>
      </div>

      <section v-if="clientTab === 'market'" class="market-shell">
        <header class="market-hero">
          <div><p class="market-eyebrow">{{ t('CATALOG / 算力目录') }}</p><h1>{{ t('算力租赁市场') }}</h1><p>{{ t('按月申请 GPU 与 CPU 节点。先看规格和库存，再比较月租。') }}</p></div>
          <dl class="market-kpis"><div><dt>{{ t('上架机型') }}</dt><dd>{{ servers.length }}</dd></div><div><dt>{{ t('可交付机型') }}</dt><dd>{{ availableModels }}</dd></div></dl>
        </header>
        <div class="market-layout">
          <aside class="market-filter" :aria-label="t('筛选节点')">
            <div class="market-heading"><h2>{{ t('筛选节点') }}</h2><button type="button" @click="resetCatalog">{{ t('重置') }}</button></div>
            <label>{{ t('搜索规格') }}<input v-model="catalog.query" :placeholder="t('如 A100、南京、EPYC')"></label>
            <label>{{ t('节点类型') }}<select :aria-label="t('节点类型')" v-model="catalog.kind"><option value="">{{ t('全部类型') }}</option><option value="gpu">{{ t('GPU 节点') }}</option><option value="cpu">{{ t('CPU 节点') }}</option></select></label>
            <details class="disclosure catalog-extra">
              <summary>{{ t('更多筛选') }}</summary>
              <div class="disclosure-body">
            <label>{{ t('机房地区') }}<select :aria-label="t('机房地区')" v-model="catalog.region"><option value="">{{ t('全部地区') }}</option><option v-for="region in regions" :key="region" :value="region">{{ region }}</option></select></label>
            <label>{{ t('单卡显存 ≥ GB') }}<input v-model.number="catalog.minVram" type="number" min="0" inputmode="numeric" :placeholder="t('不限')" :aria-label="t('最低单卡显存')"></label>
            <label>{{ t('月预算 ≤ ¥') }}<input v-model.number="catalog.maxPrice" type="number" min="0" step="0.01" inputmode="decimal" :placeholder="t('不限')" :aria-label="t('最高月预算')"></label>
              </div>
            </details>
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
                  <h3>{{ server.name }}</h3>
                  <div class="machine-region">{{ server.region || t('机房未标注') }}</div>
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
          <button type="button" @click="chosen = []; showComparison = false">{{ t('清空') }}</button><button type="button" class="market-primary" :disabled="chosenServers.length < 2" @click="openComparison">{{ t('对比规格') }}</button>
        </div>

        <Teleport to="body">
          <div v-if="detail" class="modal-overlay" @click.self="detail = null"><section class="modal-content  market-dialog" role="dialog" aria-modal="true" :aria-label="t('机型详情')" @keydown.esc="detail = null">
            <header class="market-heading"><h2>{{ detail.name }}</h2><button v-focus type="button" @click="detail = null">{{ t('关闭') }}</button></header>
            <div class="model-price-strip"><span>{{ t('整台月租') }}</span><strong>¥{{ formatMonthly(detail.price_monthly) }} <small>{{ t('/ 台 / 月') }}</small></strong><span :class="['stock-pill', { 'stock-wait': !detail.available }]">{{ detail.available ? t('可交付 {n} 台', { n: detail.available }) : t('候补') }}</span></div>
            <p>{{ detail.description || t('暂无额外说明。提交申请前可向管理员确认机房和系统环境。') }}</p>
            <dl class="market-detail-grid"><div v-for="[label, format] in compareRows.slice(0,-2)" :key="label"><dt>{{ label }}</dt><dd>{{ format(detail) }}</dd></div></dl>
            <p>{{ t('此处为月租参考价，提交时计算租期总价，审批后才占用库存。') }}</p>
            <button class="market-primary" type="button" @click="openApplyModal(detail); detail = null">{{ t('申请此机型') }}</button>
          </section></div>
          <div v-if="showComparison" class="modal-overlay" @click.self="showComparison = false"><section class="modal-content  market-dialog compare-dialog" role="dialog" aria-modal="true" :aria-label="t('机型对比')" @keydown.esc="showComparison = false">
            <header class="market-heading"><h2>{{ t('机型对比') }}</h2><button v-focus type="button" @click="showComparison = false">{{ t('关闭') }}</button></header>
            <div class="compare-controls"><label><input type="checkbox" v-model="differencesOnly"> {{ t('仅看不同规格') }}</label><p role="status">{{ t('{n} 项结果', { n: comparisonRows.length }) }}</p></div>
            <p v-if="!comparisonRows.length" class="market-empty">{{ t('当前机型的展示规格没有差异。') }}</p>
            <div v-else class="compare-table" tabindex="0" :aria-label="t('机型对比')"><table><thead><tr><th scope="col">{{ t('规格') }}</th><th v-for="item in chosenServers" :key="item.id" scope="col">{{ item.name }}</th></tr></thead>
              <tbody><tr v-for="row in comparisonRows" :key="row.label" :class="{ 'compare-different': row.differs }"><th scope="row">{{ row.label }}</th><td v-for="(value, index) in row.values" :key="chosenServers[index].id">{{ value }}</td></tr></tbody>
            </table></div>
          </section></div>
        </Teleport>
      </section>

      <section v-if="clientTab === 'my_apps'" class="my-apps-container">
        <header class="studio-heading orders-heading"><h2 ref="customerRecordsHeading" tabindex="-1">{{ t('我的节点记录') }}</h2><p>{{ t('在这里查看申请状态、交付信息和续租。') }}</p></header>
        <OrderLookup :value="myOrderID" :busy="busy" @search="id => { myOrderID = id; loadMyApps() }" />
        <div class="tools-row record-filters">
          <label>{{ t('记录状态') }} <select :aria-label="t('记录状态')" v-model="myStatusFilter" class="flat-input" :disabled="busy" @change="changeMyStatus"><option value="">{{ t('全部') }}</option><option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option></select></label>
          <label>{{ t('租期') }} <select :aria-label="t('租期')" v-model="myRentFilter" class="flat-input" :disabled="busy" @change="changeMyRent"><option value="">{{ t('全部租期') }}</option><option value="due_soon">{{ t('30 天内到期') }}</option><option value="expired">{{ t('已到期未结单') }}</option></select></label>
          <button v-if="myStatusFilter || myRentFilter || myOrderID" type="button" class="cancel-btn" :disabled="busy" @click="resetMyFilters">{{ t('清空筛选') }}</button>
        </div>
        <p v-if="myRentFilter" class="form-hint">{{ t('按到期时间从早到晚排列。') }}</p>
        <div class="app-list" :aria-busy="busy">
          <div v-for="app in myApplications" :key="app.id" class="my-app-card">
            <div class="app-head">
              <h3 class="app-title">{{ app.server_name || t('已下架的节点') }}</h3>
              <span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span>
            </div>
            <dl class="order-facts">
              <div><dt>{{ t('申请方') }}</dt><dd>{{ app.customer_name }}</dd></div>
              <div><dt>{{ t('周期') }}</dt><dd>{{ monthsText(app.duration_months) }}</dd></div>
              <div><dt>{{ t('租金报价') }}</dt><dd>¥{{ app.quoted_total }}</dd></div>
              <div><dt>{{ t('工单') }}</dt><dd><OrderNumber :id="app.id" /></dd></div>
            </dl>
            <p v-if="app.expires_at" class="lease-line">{{ t('到期：') }}{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></p>
            <div class="renew-actions" v-if="app.status === 'Approved' || app.renewal_count">
              <button v-if="app.expires_at && app.renewal_price_cents && !app.pending_renewal_id" class="cancel-btn" @click="openRenewal(app)" :disabled="busy">{{ t('申请续租') }}</button>
              <span v-if="app.pending_renewal_id" class="lease-tag due_soon">{{ t('续租待审批') }}</span>
              <button v-if="app.pending_renewal_id" class="cancel-btn" @click="openWithdrawal(app, 'withdraw-renewal')" :disabled="busy">{{ t('撤回续租') }}</button>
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
              <button v-if="app.status === 'Pending'" class="cancel-btn" @click="openWithdrawal(app, 'withdraw-order')" :disabled="busy">{{ t('撤回申请') }}</button>
            </div>
            <p v-if="app.reason">{{ t('拒绝原因：') }}{{ app.reason }}</p>
            <div v-if="app.status === 'Approved' && app.assigned_info" class="success-info">
              <div class="success-title">{{ t('🎉 节点分配信息 (请妥善保管)') }}</div><pre>{{ app.assigned_info }}</pre>
            </div>
          </div>
          <div class="tools-row" v-if="myPage || myHasMore"><button class="cancel-btn" @click="loadMyApps(myPage - 1)" :disabled="!myPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: myPage + 1 }) }}</span><button class="cancel-btn" @click="loadMyApps(myPage + 1)" :disabled="!myHasMore || busy">{{ t('下一页') }}</button></div>
          <div v-if="!busy && myApplications.length === 0" class="empty-state" role="status"><span class="empty-icon">📭</span><p>{{ myStatusFilter || myRentFilter || myOrderID ? t('没有符合筛选的申请') : t('暂无申请记录') }}</p></div>
        </div>
      </section>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay">
        <div class="modal-content  apply-dialog" role="dialog" aria-modal="true" aria-labelledby="apply-title" @keydown.esc="showModal = false; error = ''">
          <header class="apply-heading"><p class="market-eyebrow">{{ t('REQUEST / 租赁申请') }}</p><h3 class="modal-title" id="apply-title">{{ t('节点资源申请') }}</h3></header>
          <p v-if="error" class="message-error" role="alert">{{ error }}</p>
          <button v-if="existingOrderID" type="button" class="cancel-btn" :disabled="busy" @click="openExistingApplication">{{ t('查看已有申请') }} #{{ existingOrderID }}</button>
          <form class="apply-studio" novalidate @submit.prevent="submitApply">
            <div class="apply-layout">
              <div class="apply-fields">
                <h4>{{ t('申请资料') }}</h4>
            <div class="form-group"><label for="apply-name">{{ t('真实姓名/团队') }}</label><input v-focus id="apply-name" v-model="form.customer_name" autocomplete="name" class="flat-input" /></div>
            <div class="form-group"><label for="apply-contact">{{ t('联系方式') }}</label><input id="apply-contact" v-model="form.contact" class="flat-input" /></div>
            <div class="form-group"><label for="apply-months">{{ t('申请时长 (月)') }}</label><input id="apply-months" type="number" v-model.number="form.duration_months" min="1" max="36" class="flat-input" /></div>
            <div class="form-group apply-usage"><label for="apply-usage">{{ t('用途说明 (研究方向/环境需求)') }}</label><textarea id="apply-usage" v-model="form.usage_desc" rows="3" class="flat-input"></textarea></div>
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

    <div v-if="currentUser && currentUser.role === 'admin'" class="admin-dashboard-layout">
      <nav class="admin-sidebar" :aria-label="t('后台导航')">
        <p class="side-label">{{ t('运营工作台') }}</p>
        <ul class="admin-menu">
          <li v-for="item in adminSections" :key="item.key">
            <button type="button" :class="{ active: adminTab === item.key }" :aria-current="adminTab === item.key ? 'page' : undefined" :disabled="busy" @click="switchAdminTab(item.key)">
              <svg class="menu-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="item.icon"/></svg> {{ item.label }}
            </button>
          </li>
        </ul>
      </nav>

      <main class="admin-content">
        <div v-if="adminTab === 'dashboard'" class="dashboard-tab">
          <header class="page-heading">
            <div><p class="market-eyebrow">OPERATIONS / OVERVIEW</p><h2 class="page-title">{{ t('平台运营概览') }}</h2></div>
            <div class="dashboard-actions"><button type="button" class="cancel-btn" @click="refreshAdminStats" :disabled="busy">{{ t('刷新运营看板') }}</button><button class="cancel-btn" @click="downloadSummary" :disabled="busy">{{ t('下载运营汇总 CSV') }}</button></div>
          </header>
          <div class="report-health" :data-source="reportSource" role="status" aria-live="polite">
            <span class="report-health-dot" aria-hidden="true"></span>
            <div><strong>{{ t(reportStatus[reportSource].title) }}</strong><p>{{ t(reportStatus[reportSource].detail) }}</p></div>
          </div>
          <div class="stats-grid" :aria-busy="reportSource === 'loading'">
            <div class="stat-card total">
              <div class="stat-title">{{ t('总计工单') }}</div><div class="stat-value">{{ stats.total ?? '—' }}</div>
            </div>
            <div class="stat-card pending">
              <div class="stat-title">{{ t('待审批') }}</div><div class="stat-value">{{ stats.pending ?? '—' }}</div>
            </div>
            <div class="stat-card approved">
              <div class="stat-title">{{ t('已交付节点') }}</div><div class="stat-value">{{ stats.approved ?? '—' }}</div>
            </div>
          </div>
          <div class="tools-row">
            <button type="button" class="cancel-btn" :disabled="busy" @click="openPendingOrders">{{ t('查看待审批工单') }}</button>
            <button class="cancel-btn" :disabled="busy" @click="openRentQueue('due_soon')">{{ t('30 天内到期：') }}{{ stats.due_soon ?? '—' }}</button>
            <button class="cancel-btn" :disabled="busy" @click="openRentQueue('expired')">{{ t('已到期未结单：') }}{{ stats.expired ?? '—' }}</button>
            <button class="cancel-btn" @click="switchAdminTab('renewals')">{{ t('待审续租：') }}{{ stats.pending_renewals ?? '—' }}</button>
          </div>
          <p class="form-hint">{{ t('到期仅提示，不会自动回收资源或释放库存。') }}</p>
        </div>

        <div v-if="adminTab === 'applications'" class="apps-tab">
          <h2 class="page-title">{{ t('资源调度与审批中心') }}</h2>
          <div class="tools-row"><label>{{ t('工单状态') }} <select :aria-label="t('工单状态')" v-model="statusFilter" class="flat-input" :disabled="busy" @change="changeStatusFilter"><option value="">{{ t('全部') }}</option><option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option></select></label><label>{{ t('租期') }} <select :aria-label="t('租期')" v-model="adminRentFilter" class="flat-input" :disabled="busy" @change="changeRentFilter"><option value="">{{ t('全部租期') }}</option><option value="due_soon">{{ t('30 天内到期') }}</option><option value="expired">{{ t('已到期未结单') }}</option></select></label><button v-if="hasAdminOrderFilters" type="button" class="cancel-btn" :disabled="busy" @click="resetAdminOrderFilters">{{ t('清空筛选') }}</button></div>
          <p v-if="adminRentFilter" class="form-hint">{{ t('按到期时间从早到晚排列。') }}</p>
          <p v-else-if="statusFilter === 'Pending'" class="form-hint pending-queue-hint">{{ t('最早申请优先；等待时长以本次读取为准。') }}</p>
          <OrderLookup :value="adminOrderID" :busy="busy" @search="id => { adminOrderID = id; loadAdminData() }" />
          <details class="disclosure order-date-tools">
            <summary>{{ t('日期与导出') }}</summary>
            <div class="tools-row order-export">
            <label>{{ t('申请日期从') }} <input v-model="createdFrom" type="date" class="flat-input" :disabled="busy" :aria-invalid="invalidAdminDates" @change="loadAdminData()"></label>
            <label>{{ t('申请日期至') }} <input v-model="createdTo" type="date" class="flat-input" :disabled="busy" :aria-invalid="invalidAdminDates" @change="loadAdminData()"></label>
            <button type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(7)">{{ t('最近 7 天') }}</button>
            <button type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(30)">{{ t('最近 30 天') }}</button>
            <button v-if="createdFrom || createdTo" type="button" class="cancel-btn" :disabled="busy" @click="setAdminDates(0)">{{ t('清除日期') }}</button>
            <button type="button" class="cancel-btn" :disabled="busy || invalidAdminDates" @click="downloadOrders">{{ t('导出筛选工单 CSV') }}</button>
            <small>{{ t('日期按北京时间；导出符合筛选的所有页面，最多 5000 条。') }}</small>
            </div>
          </details>
          <p v-if="invalidAdminDates" role="alert" class="message-error">{{ t('开始日期不能晚于结束日期') }}</p>
          <div v-if="!invalidAdminDates" class="table-container">
            <table class="data-table" role="table">
              <thead role="rowgroup"><tr role="row"><th role="columnheader" scope="col">{{ t('申请方') }}</th><th role="columnheader" scope="col">{{ t('需求机型') }}</th><th role="columnheader" scope="col">{{ t('周期') }}</th><th role="columnheader" scope="col">{{ t('当前状态') }}</th><th role="columnheader" scope="col">{{ t('操作调度') }}</th></tr></thead>
              <tbody role="rowgroup">
                <tr role="row" v-for="app in allApplications" :key="app.id">
                  <td role="cell" :data-label="t('申请方')"><div class="user-name">{{ app.customer_name }}</div><div class="user-contact">{{ app.contact }}</div></td>
                  <td role="cell" :data-label="t('需求机型')" class="bold-text">{{ app.server_name || t('已下架节点') }}<div class="user-contact"><OrderNumber :id="app.id" /></div></td>
                  <td role="cell" :data-label="t('周期')">{{ monthsText(app.duration_months) }}<br>¥{{ app.quoted_total }}<details><summary>{{ t('申请用途') }}</summary>{{ app.usage_desc }}</details></td>
                  <td role="cell" :data-label="t('当前状态')"><span :class="['status-badge', app.status.toLowerCase()]">{{ labels[app.status] }}</span><div v-if="app.status === 'Pending'" class="order-timing"><small>{{ t('申请时间（北京时间）') }}</small><time>{{ applicationTime(app.created_at, language) }}</time><span class="waiting-time">{{ t('已等待：') }}{{ waitingTime(app.waiting_seconds, t) }}</span></div><div v-if="app.expires_at" class="lease-line">{{ formatExpiry(app.expires_at) }} <span :class="['lease-tag', app.lease_state]">{{ leaseLabels[app.lease_state] }}</span></div></td>
                  <td role="cell" :data-label="t('操作调度')" class="action-cell">
                    <div v-if="app.status === 'Pending'" class="action-buttons">
                      <button class="btn-pass" :disabled="busy" @click="error = ''; handoverOrder = app">{{ t('准备交付') }}</button>
                      <button class="btn-reject" :disabled="busy" @click="openOrderDecision(app, 'reject')">{{ t('驳回') }}</button>
                    </div>
                    <div v-else class="action-finished">
                      <span v-if="app.reason">{{ app.reason }}</span>
                      <button v-if="app.status === 'Approved' && app.pending_renewal_id" class="btn-edit" :disabled="busy" @click="openPendingRenewal(app.pending_renewal_id)">{{ t('查看待审批续租') }}</button>
                      <button v-else-if="app.status === 'Approved'" class="btn-reject" :disabled="busy" @click="openOrderDecision(app, 'complete')">{{ t('确认回收并结单') }}</button>
                    </div>
                    <button class="btn-edit" @click="openTimeline(app.id, app.server_name)">{{ t('查看工单时间线') }}</button>
                    <button class="btn-edit" @click="openQuote(app)">{{ t('查看报价单') }}</button>
                  </td>
                </tr>
                <tr role="row" v-if="!allApplications.length"><td colspan="5">{{ hasAdminOrderFilters ? t('没有符合筛选的工单') : t('暂无工单') }}</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="!invalidAdminDates && (adminPage || adminHasMore)"><button class="cancel-btn" @click="loadAdminData(adminPage - 1)" :disabled="!adminPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: adminPage + 1 }) }}</span><button class="cancel-btn" @click="loadAdminData(adminPage + 1)" :disabled="!adminHasMore || busy">{{ t('下一页') }}</button></div>
        </div>

        <div v-if="adminTab === 'renewals'" class="apps-tab">
          <h2 class="page-title">{{ t('续租审批') }}</h2>
          <p>{{ t('批准只延长现有租期，同一台机器不会再扣一份库存。') }}</p>
          <div v-if="targetRenewalID" class="tools-row"><span>{{ t('续租申请 #{id}', { id: targetRenewalID }) }}</span><button class="cancel-btn" type="button" :disabled="busy" @click="switchAdminTab('renewals')">{{ t('返回续租列表') }}</button></div>
          <div v-else class="tools-row"><label>{{ t('续租状态') }} <select :aria-label="t('续租状态')" class="flat-input" v-model="renewalStatusFilter" :disabled="busy || !!renewalLookupID" @change="loadRenewalQueue()"><option value="Pending">{{ t('待审批') }}</option><option value="Approved">{{ t('已批准') }}</option><option value="Rejected">{{ t('已拒绝') }}</option><option value="Cancelled">{{ t('已撤回') }}</option></select></label></div>
          <div v-if="!targetRenewalID" class="tools-row renewal-lookup">
            <label>{{ t('查询编号类型') }}
              <select :aria-label="t('查询编号类型')" class="flat-input" v-model="renewalLookupType" :disabled="busy" @change="renewalLookupID = ''; loadRenewalQueue()">
                <option value="application_id">{{ t('原工单号') }}</option>
                <option value="renewal_id">{{ t('续租申请号') }}</option>
              </select>
            </label>
            <OrderLookup :key="renewalLookupType" :value="renewalLookupID" :busy="busy" :renewal="renewalLookupType === 'renewal_id'"
              @search="id => { renewalLookupID = id; loadRenewalQueue() }" />
          </div>
          <p v-if="!targetRenewalID && renewalLookupID" class="form-hint" role="status">{{ t('编号查询显示全部状态。') }}</p>
          <p v-if="!targetRenewalID && !renewalLookupID && renewalStatusFilter === 'Pending'" class="form-hint pending-queue-hint">{{ t('按原工单实际到期日优先，未知日期排最后；等待时长以本次读取为准。') }}</p>
          <div class="table-container">
            <table class="data-table" role="table">
              <thead role="rowgroup"><tr role="row"><th role="columnheader" scope="col">{{ t('申请') }}</th><th role="columnheader" scope="col">{{ t('续租报价') }}</th><th role="columnheader" scope="col">{{ t('租期') }}</th><th role="columnheader" scope="col">{{ t('处理') }}</th></tr></thead>
              <tbody role="rowgroup">
                <tr role="row" v-for="entry in renewalQueue" :key="entry.id">
                  <td role="cell" :data-label="t('申请')"><strong>{{ entry.server_name }}</strong><br><small>{{ t('续租申请 #{id}', { id: entry.id }) }}</small><br>{{ entry.customer_name }} {{ t('· 原工单 #') }}{{ entry.application_id }}<p v-if="entry.note">{{ entry.note }}</p></td>
                  <td role="cell" :data-label="t('续租报价')">{{ entry.months }} {{ t('个月 · ¥') }}{{ entry.quoted_total }}<br><small>{{ t('申请时锁定 ¥') }}{{ money(entry.price_cents) }}{{ t('/月') }}</small></td>
                  <td role="cell" :data-label="t('租期')">
                    <div v-if="entry.status === 'Pending'" class="order-timing renewal-current">
                      <span :class="['lease-tag', entry.current_lease_state]">{{ leaseLabels[entry.current_lease_state] || t('到期未知') }}</span>
                      <small>{{ t('实际到期（北京时间）') }}</small><time>{{ applicationTime(entry.current_expires_at, language) }}</time>
                      <small>{{ t('申请时间（北京时间）') }}</small><time>{{ applicationTime(entry.requested_at, language) }}</time>
                      <span class="waiting-time">{{ t('已等待：') }}{{ waitingTime(entry.waiting_seconds, t) }}</span>
                    </div>
                    <div class="lease-line"><small>{{ t('申请时到期：') }}{{ applicationTime(entry.base_expires_at, language) }}</small></div>
                    <span v-if="entry.new_expires_at">{{ t('新到期：') }}{{ formatExpiry(entry.new_expires_at) }}</span>
                  </td>
                  <td role="cell" :data-label="t('处理')"><small v-if="renewalLookupID && entry.status === 'Pending'">{{ t('待审批') }}</small><div v-if="entry.status === 'Pending'" class="renew-actions">
                    <button class="btn-pass" :disabled="busy" @click="openRenewalDecision(entry, 'renew-approve')">{{ t('批准续租') }}</button>
                    <button class="btn-reject" :disabled="busy" @click="openRenewalDecision(entry, 'renew-reject')">{{ t('拒绝续租') }}</button>
                  </div>
                  <span v-else>{{ entry.status === 'Approved' ? t('已批准') : labels[entry.status] }}<span v-if="entry.decided_by_username"> · {{ entry.decided_by_username }}</span><span v-if="entry.reason"> · {{ entry.reason }}</span></span>
                  <div class="renew-actions"><button type="button" class="btn-edit" :disabled="busy" @click="openOriginalOrder(entry.application_id)">{{ t('查看原工单') }}</button><button type="button" class="btn-edit" @click="openTimeline(entry.application_id, entry.server_name)">{{ t('查看工单时间线') }}</button></div></td>
                </tr>
                <tr role="row" v-if="!renewalQueue.length"><td colspan="4">{{ busy ? t('加载中…') : targetRenewalID ? t('暂无此续租申请') : t('暂无续租申请') }}</td></tr>
              </tbody>
            </table>
          </div>
          <div class="tools-row" v-if="renewalPage || renewalHasMore"><button class="cancel-btn" @click="loadRenewalQueue(renewalPage - 1)" :disabled="!renewalPage || busy">{{ t('上一页') }}</button><span>{{ t('第 {n} 页', { n: renewalPage + 1 }) }}</span><button class="cancel-btn" @click="loadRenewalQueue(renewalPage + 1)" :disabled="!renewalHasMore || busy">{{ t('下一页') }}</button></div>
        </div>

        <div v-if="adminTab === 'products'" class="add-product-tab">
          <div class="flex-header"><h2 class="page-title">{{ t('算力节点库管理') }}</h2><button class="submit-btn" @click="openServerModal(null)">{{ t('+ 发布新节点') }}</button></div>
          <p class="form-hint">{{ t('待审批申请不占用库存，已交付工单结单后才释放。') }}</p>
          <div class="tools-row inventory-toolbar">
            <label>{{ t('搜索机型或配置') }} <input class="flat-input" v-model="inventorySearch" type="search" :placeholder="t('如 A100、南京、EPYC')"></label>
            <label>{{ t('展示与库存') }} <select class="flat-input" v-model="inventoryState" :aria-label="t('展示与库存')"><option value="">{{ t('全部机型') }}</option><option value="available">{{ t('上架 · 有库存') }}</option><option value="waiting">{{ t('上架 · 仅候补') }}</option><option value="hidden">{{ t('已下架') }}</option></select></label>
            <button v-if="inventorySearch || inventoryState" type="button" class="cancel-btn" @click="resetInventoryFilters">{{ t('清空筛选') }}</button>
            <p role="status">{{ t('{n} 项结果 · 可交付 {units} 台', { n: visibleInventoryTotals.models, units: visibleInventoryTotals.deliverable }) }}</p>
            <button type="button" class="cancel-btn" :disabled="busy || !visibleInventory.length" @click="downloadInventory">{{ t('导出当前库存 CSV') }}</button>
          </div>
          <div v-if="visibleInventory.length" class="table-container">
            <table class="data-table" role="table">
              <thead role="rowgroup"><tr role="row"><th role="columnheader" scope="col">{{ t('商品名称') }}</th><th role="columnheader" scope="col">{{ t('核心配置 (CPU/GPU)') }}</th><th role="columnheader" scope="col">{{ t('价格') }}</th><th role="columnheader" scope="col">{{ t('操作') }}</th></tr></thead>
              <tbody role="rowgroup">
                <tr role="row" v-for="server in visibleInventory" :key="server.id">
                  <td role="cell" :data-label="t('商品名称')"><strong>{{ server.name }}</strong><br><small class="inventory-region">{{ server.region || t('待确认') }}</small></td>
                  <td role="cell" :data-label="t('核心配置 (CPU/GPU)')"><div class="inventory-cpu">{{ server.cpu }}</div><div class="inventory-gpu" v-if="server.gpu">{{ server.gpu }}</div></td>
                  <td role="cell" :data-label="t('价格')" class="inventory-price">¥ {{ server.price_monthly }}{{ t('/月') }}<br><span v-if="server.active">{{ t('可交付') }} {{ server.available }} / {{ server.stock }} {{ t('台') }}</span><span v-else class="status-badge">{{ t('已下架') }}</span>
                    <small v-if="Number.isInteger(server.occupied) && Number.isInteger(server.pending_requests)" class="inventory-breakdown">{{ t('已占用') }} {{ server.occupied }} · {{ t('待审批申请') }} {{ server.pending_requests }}</small>
                  </td>
                  <td role="cell" :data-label="t('操作')"><button class="btn-edit" @click="openServerModal(server)">{{ t('编辑') }}</button><button class="btn-edit" @click="toggleServer(server)">{{ server.active ? t('下架') : t('上架') }}</button></td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-if="!visibleInventory.length" class="empty-state">{{ t('没有符合筛选的机型') }}</p>
        </div>

        <div v-if="adminTab === 'settings'" class="settings-tab">
          <h2 class="page-title">{{ t('平台客制化与安全设置') }}</h2>
          <div class="settings-layout">
            <form class="form-card studio-card" @submit.prevent="saveSettings">
              <header class="studio-heading">
                <h3>{{ t('平台与门户文案') }}</h3><p>{{ t('这些内容显示在客户登录页和门户首页。') }}</p>
              </header>
              <fieldset class="form-section">
  <legend>{{ t('平台标识') }}</legend>
  <p class="form-hint">{{ t('设置主标题及页脚署名。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="settings-name">{{ t('系统显示名称 (Logo文案)') }}</label><input id="settings-name" v-model="editSettings.platform_name"  class="flat-input"></div>
    <div class="form-group"><label for="settings-copyright">{{ t('底部公司版权声明 (Trademark)') }}</label><input id="settings-copyright" v-model="editSettings.copyright"  class="flat-input"></div></div>
</fieldset>
              <details class="disclosure"><summary>{{ t('门户介绍') }}</summary>
              <fieldset class="form-section disclosure-body" :aria-label="t('门户介绍')">
  <p class="form-hint">{{ t('留空时使用默认文案。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="settings-intro">{{ t('官网门户：公司介绍文案') }}</label><textarea id="settings-intro" v-model="editSettings.company_intro" rows="4" class="flat-input"></textarea></div>
    <div class="form-group"><label for="settings-advantages">{{ t('官网门户：企业与技术优势文案') }}</label><textarea id="settings-advantages" v-model="editSettings.enterprise_desc" rows="4" class="flat-input"></textarea></div>
    <div class="form-group field-wide"><label for="settings-contact">{{ t('官网门户：联系方式与通道') }}</label><textarea id="settings-contact" v-model="editSettings.contact_info" rows="3" class="flat-input"></textarea></div></div>
</fieldset>
              </details>
              <footer class="studio-actions"><button class="submit-btn" type="submit" :disabled="busy">{{ t('保存并发布配置') }}</button></footer>
            </form>
            <form class="form-card studio-card" @submit.prevent="changePassword">
              <header class="studio-heading">
                <h3>{{ t('账号安全') }}</h3><p>{{ t('修改密码后需要重新登录。') }}</p>
              </header>
              <details class="disclosure"><summary>{{ t('修改密码') }}</summary>
              <div class="field-stack disclosure-body">
                <div class="form-group"><label for="password-current">{{ t('原管理员密码') }}</label><input id="password-current" v-model="pwdForm.old_password" type="password" autocomplete="current-password" class="flat-input"></div>
                <div class="form-group"><label for="password-new">{{ t('新密码') }}</label><input id="password-new" v-model="pwdForm.new_password" type="password" autocomplete="new-password" aria-describedby="password-hint" class="flat-input"></div>
                <p id="password-hint" class="form-hint">{{ t('新密码至少 10 位。') }}</p>
                <div class="form-group"><label for="password-confirm">{{ t('确认新密码') }}</label><input id="password-confirm" v-model="pwdForm.confirm_password" type="password" autocomplete="new-password" class="flat-input"></div>
              </div>
              <footer class="studio-actions"><button class="submit-btn" type="submit" :disabled="busy">{{ t('立即修改密码') }}</button></footer>
              </details>
            </form>
          </div>
        </div>

      </main>
    </div>

    <Teleport to="body">
      <div v-if="showServerAdminModal" class="modal-overlay">
        <section class="modal-content  studio-dialog server-editor" role="dialog" aria-modal="true" aria-labelledby="server-editor-title" @keydown.esc="showServerAdminModal = false; error = ''">
          <header class="studio-heading dialog-heading">
            <div><h3 id="server-editor-title">{{ isEditingServer ? t('编辑节点配置') : t('发布新算力节点') }}</h3><p>{{ t('先填写机型和配置，再设置月租和库存。') }}</p></div>
            <button type="button" class="cancel-btn icon-close" :aria-label="t('关闭')" @click="showServerAdminModal = false; error = ''">×</button>
          </header>
          <form class="studio-body" novalidate @submit.prevent="saveServer">
            <p v-if="error" class="message-error" role="alert">{{ error }}</p>
            <fieldset class="form-section">
  <legend>{{ t('基本信息') }}</legend>
  <p class="form-hint">{{ t('用于租赁大厅的机型卡片。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-name">{{ t('商品名称') }}</label><input id="server-name" v-model="newServer.name" v-focus maxlength="100" class="flat-input"></div>
    <div class="form-group"><label for="server-region">{{ t('机房地区') }}</label><input id="server-region" v-model.trim="newServer.region" maxlength="60" class="flat-input"></div>
    </div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('计算与存储') }}</legend>
  <p class="form-hint">{{ t('GPU、存储和防护可在下方补充。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-cpu">{{ t('CPU 配置') }}</label><input id="server-cpu" v-model="newServer.cpu"  class="flat-input"></div>
    <div class="form-group"><label for="server-memory">{{ t('系统内存') }}</label><input id="server-memory" v-model="newServer.memory"  class="flat-input"></div>



    </div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('网络与防护') }}</legend>
  <p class="form-hint">{{ t('填写节点对外提供的网络带宽。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-bandwidth">{{ t('网络带宽') }}</label><input id="server-bandwidth" v-model="newServer.bandwidth"  class="flat-input"></div>
    </div>
</fieldset>
            <fieldset class="form-section">
  <legend>{{ t('报价与库存') }}</legend>
  <p class="form-hint">{{ t('价格按整台节点每月计算。') }}</p>
  <div class="field-grid"><div class="form-group"><label for="server-price">{{ t('月付价格 (¥)') }}</label><input id="server-price" v-model="newServer.price_monthly" type="number" step="0.01" min="0.01" class="flat-input"></div>
    <div class="form-group"><label for="server-stock">{{ t('总库存（台）') }}</label><input id="server-stock" v-model.number="newServer.stock" type="number" min="1" max="10000" class="flat-input"></div></div>
</fieldset>
            <details class="disclosure server-extra">
              <summary>{{ t('补充规格与说明') }}</summary>
              <div class="field-grid disclosure-body"><div class="form-group"><label for="server-storage">{{ t('存储规格') }}</label><input id="server-storage" v-model.trim="newServer.storage" maxlength="100" class="flat-input"></div>
                <div class="form-group"><label for="server-gpu">{{ t('GPU 配置 (可选)') }}</label><input id="server-gpu" v-model="newServer.gpu"  class="flat-input"></div>
                <div class="form-group"><label for="server-gpu-count">{{ t('GPU 卡数（可选）') }}</label><input id="server-gpu-count" v-model.number="newServer.gpu_count" type="number" min="1" max="32" class="flat-input"></div>
                <div class="form-group"><label for="server-vram">{{ t('单卡显存（GB，可选）') }}</label><input id="server-vram" v-model.number="newServer.vram_gb" type="number" min="1" max="2048" class="flat-input"></div>
                <div class="form-group"><label for="server-defense">{{ t('防御能力') }}</label><input id="server-defense" v-model="newServer.defense"  class="flat-input"></div>
                <div class="form-group field-wide"><label for="server-description">{{ t('机型说明') }}</label><textarea id="server-description" v-model.trim="newServer.description" rows="2" maxlength="1000" class="flat-input"></textarea></div></div>
            </details>
            <footer class="studio-actions">
              <button type="button" class="cancel-btn" @click="showServerAdminModal = false; error = ''">{{ t('取消') }}</button>
              <button type="submit" class="submit-btn" :disabled="busy">{{ isEditingServer ? t('保存修改') : t('确认发布') }}</button>
            </footer>
          </form>
        </section>
      </div>
    </Teleport>

    <Teleport to="body">
      <div v-if="handoverOrder" class="modal-overlay" @click.self="!busy && (handoverOrder = null)">
        <section class="modal-content studio-dialog handover-dialog" role="dialog" aria-modal="true" aria-labelledby="handover-title" @keydown.esc="!busy && (handoverOrder = null)">
          <header class="studio-heading dialog-heading">
            <div><p class="market-eyebrow">{{ t('工单 #') }}{{ handoverOrder.id }}</p><h2 id="handover-title">{{ t('准备交付') }}</h2><p>{{ handoverOrder.server_name }}</p></div>
          </header>
          <form class="studio-body" @submit.prevent="approveApp(handoverOrder.id, approvalDrafts[handoverOrder.id])">
            <p v-if="error" class="message-error" role="alert">{{ error }}</p>
            <div class="form-group">
              <label for="handover-note">{{ t('交付说明') }}</label>
              <textarea v-focus id="handover-note" rows="4" v-model="approvalDrafts[handoverOrder.id]" class="flat-input" aria-describedby="handover-hint"></textarea>
              <p id="handover-hint" class="form-hint">{{ t('客户可见。填写节点标识和安全交接方式，请勿粘贴密码、私钥或令牌。') }}</p>
            </div>
            <footer class="studio-actions"><button type="button" class="cancel-btn" :disabled="busy" @click="handoverOrder = null">{{ t('取消') }}</button><button type="submit" class="submit-btn" :disabled="busy">{{ t('开通交付') }}</button></footer>
          </form>
        </section>
      </div>
      <OrderDecision v-if="orderDecision" :order="orderDecision.order" :mode="orderDecision.mode" :busy="busy" :error="error"
        @close="orderDecision = null; error = ''" @decide="body => decide(orderDecision.order.id, body)" />
      <OrderDecision v-if="renewalDecision" :order="renewalDecision.entry" :mode="renewalDecision.mode" :busy="busy" :error="error"
        @close="renewalDecision = null; error = ''" @decide="body => changeRenewal(renewalDecision.entry.id, body)" />
      <OrderDecision v-if="withdrawal" :order="withdrawal.order" :mode="withdrawal.mode" :busy="busy" :error="error"
        @close="withdrawal = null; error = ''" @decide="confirmWithdrawal" />
      <OrderTimeline v-if="timeline" :order="timeline" :events="timeline.events" :page="timeline.page"
        :loading="timeline.loading" :error="timeline.error" :more="timeline.more"
        @close="timeline = null" @page="loadTimelinePage" @open-order="viewCustomerOrder" />
      <OrderQuote v-if="quoteOrder" :order="quoteOrder" @close="quoteOrder = null" />
      <CustomerNotices v-if="inboxOpen" :items="noticeItems" :loading="noticeLoading" :error="noticeError" :saving="noticeSaving"
        @close="inboxOpen = false" @refresh="refreshNotices" @read="markNoticeRead" @read-all="markVisibleNoticesRead" @order="viewNoticeOrder" />
    </Teleport>

    <footer class="app-footer" v-if="globalSettings.copyright">
      {{ globalSettings.copyright }}
    </footer>
  </div>
</template>

<script setup>
import { recentBeijingDates } from './beijingDates.mjs'
import { t, monthsText, language, setLanguage, serviceMessage } from './i18n.js'
import { applicationTime, waitingTime } from './orderTiming.mjs'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import OrderTimeline from './OrderTimeline.vue'
import OrderQuote from './OrderQuote.vue'
import CustomerNotices from './CustomerNotices.vue'
import OrderLookup from './OrderLookup.vue'
import OrderNumber from './OrderNumber.vue'
import OrderDecision from './OrderDecision.vue'
import { loadOrderPage } from './orderPages.mjs'
import { filterInventory, inventoryTotals, inventoryCSV } from './inventoryFilters.mjs'
import { catalogResults, emptyCatalogFilters } from './catalog.js'

const vFocus = { mounted: element => element.focus({ preventScroll: true }) }
const currentUser = ref(null)
const isLoginMode = ref(true)
const authForm = ref({ username: '', password: '' })
const clientTab = ref('portal')
const servers = ref([])
const inventorySearch = ref('')
const inventoryState = ref('')
const visibleInventory = computed(() => filterInventory(servers.value, inventorySearch.value, inventoryState.value))
const visibleInventoryTotals = computed(() => inventoryTotals(visibleInventory.value))
const resetInventoryFilters = () => { inventorySearch.value = ''; inventoryState.value = '' }
const myApplications = ref([])
const customerRecordsHeading = ref(null)
const showModal = ref(false)
const existingOrderID = ref(null)
const selectedServer = ref(null)
const blankApply = () => ({ customer_name: '', contact: '', usage_desc: '', duration_months: 1 })
const form = ref(blankApply())
const adminTab = ref('dashboard')
const stats = ref({})
const reportSource = ref('loading')
const reportStatus = {
  loading: { title:'正在读取运营数据', detail:'正在查询当前统计，请稍候。' },
  reports: { title:'独立报表服务正常', detail:'看板统计来自独立只读报表服务。' },
  fallback: { title:'报表服务暂不可用', detail:'看板已从核心数据库读取实时统计；CSV 导出暂可能不可用，可刷新或稍后重试。' },
  unconfigured: { title:'报表服务未配置', detail:'看板使用核心数据库的实时统计；配置独立报表服务后即可导出运营汇总。' },
  demo: { title:'本地演示统计', detail:'当前为虚构演示数据，与实际报表服务及业务数据库隔离。' },
  unknown: { title:'统计来源未确认', detail:'已取得统计，但当前服务未提供来源标记。' },
  unavailable: { title:'暂无法读取运营数据', detail:'无法确认当前统计，数字不显示为零。请刷新重试；工单操作仍可独立使用。' }
}
const allApplications = ref([])
const approvalDrafts = ref({})
const handoverOrder = ref(null)
const orderDecision = ref(null)
const renewalDecision = ref(null)
const withdrawal = ref(null)
const openWithdrawal = (order, mode) => {
  error.value = ''; notice.value = ''
  withdrawal.value = { order, mode }
}
const openRenewalDecision = (entry, mode) => {
  error.value = ''; notice.value = ''
  renewalDecision.value = { entry, mode }
}
const openOrderDecision = (order, mode) => { error.value = ''; orderDecision.value = {order,mode} }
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
const targetRenewalID = ref(null)
const renewalLookupType = ref('application_id')
const renewalLookupID = ref('')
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
const differencesOnly = ref(false)
const openComparison = () => { differencesOnly.value = false; showComparison.value = true }
const statusFilter = ref('')
const createdFrom = ref('')
const createdTo = ref('')
const invalidAdminDates = computed(() => Boolean(createdFrom.value && createdTo.value && createdFrom.value > createdTo.value))
const myRentFilter = ref('')
const myStatusFilter = ref('')
const myHasMore = ref(false)
const myOrderID = ref('')
const adminOrderID = ref('')
const adminRentFilter = ref('')
const adminSections = computed(() => [
  {key:'dashboard', icon:'M3 3v18h18M8 16v-4m5 4V8m5 8V5', label:t('数据看板')},
  {key:'applications', icon:'M8 4H5v17h14V4h-3M8 3h8v4H8zM8 11h8m-8 5h6', label:t('工单审批')},
  {key:'renewals', icon:'M4 6h16v15H4zM4 10h16M8 3v5m8-5v5m-8 7h4', label:t('续租审批')},
  {key:'products', icon:'m3 7 9-4 9 4v10l-9 4-9-4zm0 0 9 4 9-4m-9 4v10', label:t('节点商品管理')},
  {key:'settings', icon:'M4 7h16M4 17h16m-11-3v6m6-16v6', label:t('平台客制化')},
])
const myPage = ref(0)
const adminPage = ref(0)
const adminHasMore = ref(false)
const renewalHasMore = ref(false)
const hasAdminOrderFilters = computed(() => Boolean(adminOrderID.value || statusFilter.value || adminRentFilter.value || createdFrom.value || createdTo.value))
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
const comparisonRows = computed(() => compareRows.value.map(([label,format]) => {
  const values = chosenServers.value.map(format)
  return { label, values, differs: new Set(values).size > 1 }
}).filter(row => !differencesOnly.value || row.differs))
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
  resetInventoryFilters()
  chosen.value = []; detail.value = null; showComparison.value = false; resetCatalog()
  myApplications.value = []
  allApplications.value = []
  stats.value = {}; reportSource.value = 'loading'
  approvalDrafts.value = {}
  handoverOrder.value = null
  orderDecision.value = null
  renewalDecision.value = null
  withdrawal.value = null
  renewalFor.value = null; timeline.value = null; quoteOrder.value = null; renewalQueue.value = []; targetRenewalID.value = null; renewalLookupID.value = ''; renewalLookupType.value = 'application_id'; renewalStatusFilter.value = 'Pending'; renewalPage.value = 0
  notice.value = ''
  error.value = ''
  authForm.value = { username: '', password: '' }
  showModal.value = false
  showServerAdminModal.value = false
  selectedServer.value = null
  form.value = blankApply()
  myPage.value = 0
  adminPage.value = 0; adminHasMore.value = false; renewalHasMore.value = false
  statusFilter.value = ''; createdFrom.value = ''; createdTo.value = ''
  myRentFilter.value = ''; myStatusFilter.value = ''; myHasMore.value = false
  myOrderID.value = ''; adminOrderID.value = ''
  adminRentFilter.value = ''
  pwdForm.value = { old_password: '', new_password: '', confirm_password: '' }
}

const api = async (path, { method = 'GET', body, withHeaders = false } = {}) => {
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
    throw Object.assign(new Error(detail), { status: response.status, existingOrderID: data.existing_order_id })
  }
  return withHeaders ? { data, headers: response.headers } : data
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
  const query = new URLSearchParams()
  if (myRentFilter.value) query.set('rental_window', myRentFilter.value)
  if (myStatusFilter.value) query.set('status', myStatusFilter.value)
  if (myOrderID.value) query.set('order_id', myOrderID.value)
  const result = await loadOrderPage(q => api('/me/applications?' + q), query, page, pageSize)
  myApplications.value = result.rows
  myHasMore.value = result.hasMore
  myPage.value = result.page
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
  myStatusFilter.value = ''; myRentFilter.value = ''; myOrderID.value = ''
  loadMyApps()
}
const adminOrderQuery = () => {
  const query = new URLSearchParams()
  if (adminOrderID.value) query.set('order_id', adminOrderID.value)
  if (createdFrom.value) query.set('created_from', createdFrom.value)
  if (createdTo.value) query.set('created_to', createdTo.value)
  if (statusFilter.value) query.set('status', statusFilter.value)
  if (adminRentFilter.value) query.set('rental_window', adminRentFilter.value)
  return query
}
const fetchAdminStats = async () => {
  const token = sessionStorage.getItem('rental.session')
  const sameAdmin = () => currentUser.value?.role === 'admin' && token === sessionStorage.getItem('rental.session')
  reportSource.value = 'loading'; stats.value = {}
  try {
    const { data, headers } = await api('/admin/stats', { withHeaders: true })
    if (!sameAdmin()) return
    const keys = ['total','pending','approved','due_soon','expired','pending_renewals']
    if (!data || !keys.every(key => Number.isSafeInteger(data[key]) && data[key] >= 0)) throw new Error('invalid statistics')
    stats.value = data
    const source = headers.get('X-Rental-Report-Source')
    reportSource.value = ['reports','fallback','unconfigured','demo'].includes(source) ? source : 'unknown'
  } catch (e) {
    if (!sameAdmin()) return
    stats.value = {}; reportSource.value = 'unavailable'
  }
}
const refreshAdminStats = () => run(fetchAdminStats)
const fetchAdminData = async (page = 0) => {
  const token = sessionStorage.getItem('rental.session')
  const [, result] = await Promise.all([
    fetchAdminStats(),
    loadOrderPage(q => api('/admin/applications?' + q), adminOrderQuery(), page, pageSize),
  ])
  if (currentUser.value?.role !== 'admin' || token !== sessionStorage.getItem('rental.session')) return
  allApplications.value = result.rows
  adminHasMore.value = result.hasMore
  adminPage.value = result.page
}
const loadAdminData = (page = 0) => {
  if (!invalidAdminDates.value) return run(() => fetchAdminData(page))
}
const resetAdminOrderFilters = () => {
  adminOrderID.value = ''; statusFilter.value = ''; adminRentFilter.value = ''
  createdFrom.value = ''; createdTo.value = ''
  loadAdminData()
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
const openOriginalOrder = id => {
  adminOrderID.value = String(id)
  statusFilter.value = ''; adminRentFilter.value = ''
  createdFrom.value = ''; createdTo.value = ''
  adminTab.value = 'applications'
  loadAdminData()
}
const openPendingOrders = () => {
  adminOrderID.value = ''
  adminTab.value = 'applications'
  createdFrom.value = ''; createdTo.value = ''; adminRentFilter.value = ''
  statusFilter.value = 'Pending'
  loadAdminData()
}
const openRentQueue = window => {
  adminOrderID.value = ''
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
const openApplyModal = (server) => { existingOrderID.value = null; error.value = ''; selectedServer.value = server; form.value = blankApply(); showModal.value = true }
const openExistingApplication = () => run(async () => {
  const id = existingOrderID.value
  if (!id) return
  showModal.value = false; existingOrderID.value = null
  clientTab.value = 'my_apps'; myStatusFilter.value = ''; myRentFilter.value = ''; myOrderID.value = String(id)
  myApplications.value = []; myPage.value = 0; myHasMore.value = false
  await nextTick(); customerRecordsHeading.value?.focus(); await fetchMyData()
})
const submitApply = () => run(async () => {
  existingOrderID.value = null
  try {
    await api('/applications', { method: 'POST', body: { server_id: selectedServer.value.id, ...form.value } })
  } catch (e) {
    if (e.status === 409 && Number.isSafeInteger(e.existingOrderID) && e.existingOrderID > 0) existingOrderID.value = e.existingOrderID
    throw e
  }
  showModal.value = false
  clientTab.value = 'my_apps'
  myRentFilter.value = ''; myStatusFilter.value = ''; myOrderID.value = ''
  await fetchMyData()
  notice.value = t('申请已提交，报价已保留，管理员审批后才会占用库存。')
})
const confirmWithdrawal = () => run(async () => {
  const item = withdrawal.value
  if (!item) return
  const renewal = item.mode === 'withdraw-renewal'
  const path = renewal ? '/me/renewals/' + item.order.pending_renewal_id : '/me/applications/' + item.order.id
  await api(path + '/cancel', { method: 'POST' })
  withdrawal.value = null
  await fetchMyData(myPage.value)
  notice.value = renewal ? t('续租已撤回，原租期不变。') : t('申请已撤回。')
})
const switchAdminTab = (tab) => {
  adminTab.value = tab
  if (tab === 'dashboard' || tab === 'applications') loadAdminData()
  if (tab === 'products') fetchServers()
  if (tab === 'renewals') {
    if (targetRenewalID.value) renewalQueue.value = []
    targetRenewalID.value = null; renewalStatusFilter.value = 'Pending'; renewalLookupID.value = ''; renewalLookupType.value = 'application_id'; loadRenewalQueue()
  }
}
const decide = (id, body) => run(async () => {
  await api('/admin/applications/' + id, { method: 'PUT', body })
  delete approvalDrafts.value[id]
  if (handoverOrder.value?.id === id) handoverOrder.value = null
  if (orderDecision.value?.order.id === id) orderDecision.value = null
  await fetchAdminData(adminPage.value)
  notice.value = t('工单已更新。')
})
const approveApp = (id, info) => {
  const note = (info || '').trim()
  if (/-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----/.test(note)) {
    error.value = t('交付说明含有私钥标记，请移除后通过安全渠道交接。')
    return
  }
  return decide(id, { status: 'Approved', assigned_info: note })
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
const markNoticeRead = n => n.read_at ? undefined : readNotices([n], false)
const markVisibleNoticesRead = () => readNotices(noticeItems.value.filter(n => !n.read_at), true)
const readNotices = async (items, batch) => {
  if (currentUser.value?.role !== 'user' || noticeSaving.value || noticeLoading.value || !items.length) return
  const session = noticeSession
  noticeSaving.value = true
  noticeError.value = ''
  try {
    if (batch) await api('/me/notices/read-batch', { method: 'POST', body: { items: items.map(({ source, event_id }) => ({ source, event_id })) } })
    else await api('/me/notices/' + items[0].source + '/' + items[0].event_id + '/read', { method: 'POST' })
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
  if (currentUser.value?.role === 'user') openTimeline(n.application_id, n.server_name, true)
}
const viewCustomerOrder = () => {
  const order = timeline.value
  if (!order?.fromNotice || order.loading || order.error || currentUser.value?.role !== 'user' || busy.value) return
  return run(async () => {
    timeline.value = null
    myStatusFilter.value = ''; myRentFilter.value = ''; myOrderID.value = String(order.id)
    myApplications.value = []; myPage.value = 0; myHasMore.value = false
    clientTab.value = 'my_apps'
    await nextTick()
    customerRecordsHeading.value?.focus()
    await fetchMyData()
  })
}
const openTimeline = (id, name, fromNotice = false) => {
  const scope = currentUser.value?.role === 'admin' ? 'admin' : 'me'
  timeline.value = { id, name, scope, fromNotice, events: [], page: 0, loading: false, error: '', more: false }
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
const openPendingRenewal = id => run(async () => {
  targetRenewalID.value = id
  renewalQueue.value = []
  renewalPage.value = 0; renewalHasMore.value = false
  adminTab.value = 'renewals'
  await fetchRenewalQueue()
})
const fetchRenewalQueue = async (page = 0) => {
  if (targetRenewalID.value) {
    const entry = await api('/admin/renewals/' + targetRenewalID.value)
    renewalQueue.value = [entry]
    return
  }
  const query = renewalLookupID.value ? { [renewalLookupType.value]:renewalLookupID.value } : { status:renewalStatusFilter.value }
  const result = await loadOrderPage(q => api('/admin/renewals?' + q), query, page, pageSize)
  renewalQueue.value = result.rows
  renewalHasMore.value = result.hasMore
  renewalPage.value = result.page
}
const loadRenewalQueue = (page = 0) => run(() => fetchRenewalQueue(page))
const changeRenewal = (id, data) => run(async () => {
  try {
    await api('/admin/renewals/' + id, { method:'PUT', body:data })
  } catch (e) {
    if (targetRenewalID.value !== id || e.status !== 409) throw e
    // A second administrator or the customer may already have handled this one.
    const updated = await api('/admin/renewals/' + id)
    if (updated.status === 'Pending') throw e
    renewalQueue.value = [updated]
    renewalDecision.value = null
    notice.value = t('此续租状态已更新，已显示最新结果。')
    return
  }
  renewalDecision.value = null
  await fetchRenewalQueue(renewalPage.value)
  notice.value = data.status === 'Approved' ? t('续租已批准，原租期已更新。') : t('续租已拒绝，原租期不变。')
})
const downloadInventory = () => {
  if (currentUser.value?.role !== 'admin' || busy.value || !visibleInventory.value.length) return
  const link = document.createElement('a')
  const url = URL.createObjectURL(new Blob([inventoryCSV(visibleInventory.value)], {type:'text/csv;charset=utf-8'}))
  link.href = url
  link.download = 'rental-inventory.csv'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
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
