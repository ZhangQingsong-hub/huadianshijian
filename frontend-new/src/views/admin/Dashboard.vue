<template>
  <div class="dashboard">
    <h2 class="admin-page-title">数据看板</h2>

    <!-- KPI Cards -->
    <div class="admin-kpi-grid">
      <div class="admin-kpi-card">
        <div class="kpi-icon kpi-icon-pink"><AppIcon name="dollar" :size="24" /></div>
        <div class="kpi-label">今日营收</div>
        <div class="kpi-value">¥{{ formatNumber(kpi.todayRevenue) }}</div>
        <div class="kpi-sub">{{ kpi.revenueGrowth }}% 较昨日</div>
      </div>
      <div class="admin-kpi-card">
        <div class="kpi-icon kpi-icon-purple"><AppIcon name="bag" :size="24" /></div>
        <div class="kpi-label">今日订单</div>
        <div class="kpi-value">{{ kpi.todayOrders }}</div>
        <div class="kpi-sub">共 {{ kpi.pendingOrders }} 笔待处理</div>
      </div>
      <div class="admin-kpi-card">
        <div class="kpi-icon kpi-icon-emerald"><AppIcon name="user-plus" :size="24" /></div>
        <div class="kpi-label">新增用户</div>
        <div class="kpi-value">{{ kpi.newUsers }}</div>
        <div class="kpi-sub">今日注册</div>
      </div>
      <div class="admin-kpi-card">
        <div class="kpi-icon kpi-icon-amber"><AppIcon name="alert" :size="24" /></div>
        <div class="kpi-label">低库存预警</div>
        <div class="kpi-value" style="color:#F59E0B">{{ kpi.lowStock }}</div>
        <div class="kpi-sub">库存不足 10 件</div>
      </div>
    </div>

    <!-- Charts -->
    <div class="charts-grid">
      <div class="admin-chart-card">
        <h3 class="admin-chart-title">近 7 天营收趋势</h3>
        <div ref="revenueChartRef" class="chart-box"></div>
      </div>
      <div class="admin-chart-card">
        <h3 class="admin-chart-title">热销花卉 Top 5</h3>
        <div ref="pieChartRef" class="chart-box"></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, nextTick, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import api from '../../api'
import AppIcon from '../../components/AppIcon.vue'

const kpi = ref({
  todayRevenue: 0,
  todayOrders: 0,
  newUsers: 0,
  lowStock: 0,
  revenueGrowth: 0,
  pendingOrders: 0
})

const revenueChartRef = ref(null)
const pieChartRef = ref(null)
let revenueChart = null
let pieChart = null

function formatNumber(num) {
  return Number(num || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

async function fetchDashboard() {
  try {
    const res = await api.get('/admin/dashboard')
    const data = res.data || res
    if (data) {
      kpi.value.todayRevenue = data.today_revenue ?? data.todayRevenue ?? 0
      kpi.value.todayOrders = data.today_orders ?? data.todayOrders ?? 0
      kpi.value.newUsers = data.new_users ?? data.newUsers ?? 0
      kpi.value.lowStock = data.low_stock ?? data.lowStock ?? 0
      kpi.value.revenueGrowth = data.revenue_growth ?? data.revenueGrowth ?? 0
      kpi.value.pendingOrders = data.pending_orders ?? data.pendingOrders ?? 0
    }
    return data
  } catch {
    // fallback to demo data
    kpi.value = { todayRevenue: 0, todayOrders: 0, newUsers: 0, lowStock: 0, revenueGrowth: 0, pendingOrders: 0 }
  }
}

async function fetchCharts() {
  try {
    const res = await api.get('/admin/dashboard/charts')
    const data = res.data || res
    console.log('[Dashboard] charts API response:', JSON.stringify(data))
    return data || {}
  } catch (e) {
    console.error('[Dashboard] charts API error:', e)
    return {}
  }
}

function initRevenueChart(chartData) {
  if (!revenueChartRef.value) {
    console.error('[Dashboard] revenueChartRef is null')
    return
  }
  const rect = revenueChartRef.value.getBoundingClientRect()
  console.log('[Dashboard] chart container size:', rect.width, 'x', rect.height)
  console.log('[Dashboard] chartData:', JSON.stringify(chartData))
  revenueChart = echarts.init(revenueChartRef.value)

  const days = chartData.revenue_days || chartData.revenueDays || []
  const values = chartData.revenue_values || chartData.revenueValues || []
  console.log('[Dashboard] days:', days, 'values:', values)

  revenueChart.setOption({
    tooltip: { trigger: 'axis' },
    grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
    xAxis: { type: 'category', data: days, boundaryGap: false, axisLine: { lineStyle: { color: 'var(--border, #ccc)' } } },
    yAxis: { type: 'value', splitLine: { lineStyle: { color: 'var(--border, #eee)', type: 'dashed' } } },
    series: [{
      name: '营收',
      type: 'line',
      smooth: true,
      data: values,
      lineStyle: { color: '#f472b6', width: 3 },
      areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
        { offset: 0, color: 'rgba(244,114,182,0.35)' },
        { offset: 1, color: 'rgba(244,114,182,0.02)' }
      ]) },
      itemStyle: { color: '#f472b6' },
      symbol: 'circle',
      symbolSize: 6
    }]
  })
}

function initPieChart(chartData) {
  if (!pieChartRef.value) return
  pieChart = echarts.init(pieChartRef.value)

  const pieData = chartData.top_flowers || chartData.topFlowers || [
    { name: '红玫瑰', value: 85 },
    { name: '百合', value: 62 },
    { name: '康乃馨', value: 48 },
    { name: '向日葵', value: 35 },
    { name: '郁金香', value: 30 }
  ]

  pieChart.setOption({
    tooltip: { trigger: 'item', formatter: '{b}: {c} 单 ({d}%)' },
    legend: { orient: 'vertical', right: '5%', top: 'center', textStyle: { color: 'var(--text, #666)' } },
    series: [{
      name: '热销花卉',
      type: 'pie',
      radius: ['42%', '72%'],
      center: ['40%', '50%'],
      avoidLabelOverlap: false,
      itemStyle: { borderRadius: 6, borderColor: 'var(--bg, #fff)', borderWidth: 3 },
      label: { show: false },
      emphasis: { label: { show: true, fontSize: 14, fontWeight: 'bold' } },
      data: pieData,
      color: ['#f472b6', '#fb923c', '#a78bfa', '#34d399', '#38bdf8']
    }]
  })
}

onMounted(async () => {
  await nextTick()
  const chartData = await fetchCharts()
  initRevenueChart(chartData)
  initPieChart(chartData)
  fetchDashboard()
})

function handleResize() {
  revenueChart?.resize()
  pieChart?.resize()
}

window.addEventListener('resize', handleResize)

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  revenueChart?.dispose()
  pieChart?.dispose()
})
</script>

<style scoped>
.admin-page-title { margin-bottom: 24px; }

.charts-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}
@media (max-width: 1024px) {
  .charts-grid { grid-template-columns: 1fr; }
  .admin-kpi-grid { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 480px) {
  .admin-kpi-grid { grid-template-columns: 1fr; }
}

.chart-box {
  width: 100%;
  height: 320px;
}
</style>
