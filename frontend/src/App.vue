<template>
  <div class="cyber-dashboard">
    <el-card class="box-card">
      <template #header>
        <div class="card-header">
          <span>Cyber-Agent Hub Dashboard</span>
        </div>
      </template>
      <div class="input-section">
        <el-input v-model="targetUrl" placeholder="Target URL (e.g., http://vulnerable-target:8081)" />
        <el-button type="primary" @click="startScan">Start Scan</el-button>
      </div>

      <el-divider>Scan Progress</el-divider>
      <div class="log-container">
        <div v-for="(log, index) in logs" :key="index" class="log-item">
          <span class="timestamp">[{{ new Date().toLocaleTimeString() }}]</span>
          <span class="message">{{ log }}</span>
        </div>
      </div>

      <el-divider>Attack Path Topology (Mermaid)</el-divider>
      <div id="mermaid-container" ref="mermaidDiv" class="mermaid-container">
        {{ mermaidCode }}
      </div>

      <el-divider>Risk Assessment (GRC)</el-divider>
      <div class="grc-section">
        <el-form :inline="true">
          <el-form-item label="Asset Value ($)">
            <el-input-number v-model="assetValue" @change="calculateALE" />
          </el-form-item>
          <el-form-item label="Exposure Factor (EF)">
            <el-input-number v-model="exposureFactor" :min="0" :max="1" :step="0.1" @change="calculateALE" />
          </el-form-item>
          <el-form-item label="Annual Loss Expectancy (ALE)">
            <el-tag type="danger">${{ aleResult }}</el-tag>
          </el-form-item>
        </el-form>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import axios from 'axios'
import mermaid from 'mermaid'

const targetUrl = ref('http://vulnerable-target:8081')
const logs = ref<string[]>([])
const mermaidCode = ref('graph LR\nA[Scan Entry] --> B[Identified Vuln] --> C[POC Generation] --> D[Evasion]')
const assetValue = ref(100000)
const exposureFactor = ref(0.8)
const aleResult = ref(0)
const mermaidDiv = ref<HTMLElement | null>(null)

const calculateALE = () => {
  aleResult.value = assetValue.value * exposureFactor.value * 1 // ARO = 1 for MVP
}

const startScan = async () => {
  logs.value.push('Initializing autonomous task...')
  try {
    await axios.post('http://localhost:8080/scan', { target: targetUrl.value })
  } catch (err) {
    logs.value.push('Error initiating scan: ' + err)
  }
}

onMounted(() => {
  mermaid.initialize({ startOnLoad: false })
  renderMermaid()
  calculateALE()

  const socket = new WebSocket('ws://localhost:8080/ws')
  socket.onmessage = (event) => {
    const data = JSON.parse(event.data)
    const content = typeof data.content === 'string' ? data.content : JSON.stringify(data.content)
    logs.value.push(`[${data.step}] ${content}`)

    // Update mermaid chart dynamically based on steps
    if (data.step === 'recon') {
        mermaidCode.value += '\nB --> ReconDone[Service Found]'
        renderMermaid()
    } else if (data.step === 'exploit') {
        mermaidCode.value += '\nC --> POCGenerated[POC Created]'
        renderMermaid()
    }
  }
})

const renderMermaid = async () => {
  await nextTick()
  if (mermaidDiv.value) {
    mermaidDiv.value.removeAttribute('data-processed')
    await mermaid.run({
        nodes: [mermaidDiv.value]
    })
  }
}
</script>

<style scoped>
.cyber-dashboard {
  max-width: 1000px;
  margin: 20px auto;
  font-family: 'Courier New', Courier, monospace;
}
.log-container {
  background: #1e1e1e;
  color: #00ff00;
  padding: 15px;
  height: 200px;
  overflow-y: auto;
  border-radius: 5px;
  margin-bottom: 20px;
}
.log-item {
  margin: 5px 0;
}
.timestamp {
  color: #888;
  margin-right: 10px;
}
.mermaid-container {
  background: white;
  padding: 20px;
  border: 1px solid #ddd;
  border-radius: 5px;
  margin: 20px 0;
  min-height: 150px;
}
.input-section {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
}
</style>
