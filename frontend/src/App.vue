<template>
  <div class="app-container">
    <!-- 侧边栏 -->
    <div class="sidebar">
      <div class="sidebar-header">
        <h2>对话列表</h2>
        <button class="new-chat-btn" @click="createNewConversation" :disabled="!isAuthenticated">
          新建对话
        </button>
      </div>
      <div class="conversation-list">
        <div 
          v-for="conv in conversations" 
          :key="conv.id"
          :class="['conversation-item', { active: currentConversation?.id === conv.id }]"
          @click="selectConversation(conv)"
        >
          {{ conv.title }}
        </div>
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="main-content">
      <div class="chat-header">
        <h1>{{ currentConversation?.title || 'AI聊天助手' }}</h1>
        <div class="auth-buttons">
          <button v-if="!isAuthenticated" class="auth-btn primary" @click="showLoginModal = true">
            登录
          </button>
          <button v-if="!isAuthenticated" class="auth-btn" @click="showRegisterModal = true">
            注册
          </button>
          <button v-if="isAuthenticated" class="auth-btn" @click="logout">
            退出
          </button>
        </div>
      </div>

      <div class="chat-messages" ref="messagesContainer">
        <div v-for="(msg, index) in messages" :key="index" :class="['message', msg.role]">
          {{ msg.content }}
        </div>
        <div v-if="isTyping" class="message ai typing">
          思考中...
        </div>
      </div>

      <div class="chat-input">
        <div class="input-group">
          <input
            v-model="inputMessage"
            @keyup.enter="sendMessage"
            placeholder="输入您的问题..."
            :disabled="!isAuthenticated || isLoading"
          >
          <button @click="sendMessage" :disabled="!isAuthenticated || isLoading || !inputMessage.trim()">
            {{ isLoading ? '发送中...' : '发送' }}
          </button>
        </div>
      </div>
    </div>

    <!-- 登录模态框 -->
    <div v-if="showLoginModal" class="login-modal" @click.self="showLoginModal = false">
      <div class="modal-content">
        <div class="modal-header">
          <h2>登录</h2>
        </div>
        <div class="form-group">
          <label>用户名</label>
          <input v-model="loginData.username" placeholder="请输入用户名">
        </div>
        <div class="form-group">
          <label>密码</label>
          <input v-model="loginData.password" type="password" placeholder="请输入密码">
        </div>
        <div class="modal-actions">
          <button class="secondary" @click="showLoginModal = false">取消</button>
          <button class="primary" @click="login">登录</button>
        </div>
      </div>
    </div>

    <!-- 注册模态框 -->
    <div v-if="showRegisterModal" class="login-modal" @click.self="showRegisterModal = false">
      <div class="modal-content">
        <div class="modal-header">
          <h2>注册</h2>
        </div>
        <div class="form-group">
          <label>用户名</label>
          <input v-model="registerData.username" placeholder="请输入用户名">
        </div>
        <div class="form-group">
          <label>密码</label>
          <input v-model="registerData.password" type="password" placeholder="请输入密码（至少6位）">
        </div>
        <div class="modal-actions">
          <button class="secondary" @click="showRegisterModal = false">取消</button>
          <button class="primary" @click="register">注册</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'App',
  data() {
    return {
      isAuthenticated: false,
      token: localStorage.getItem('token'),
      conversations: [],
      currentConversation: null,
      messages: [],
      inputMessage: '',
      isLoading: false,
      isTyping: false,
      showLoginModal: false,
      showRegisterModal: false,
      loginData: {
        username: '',
        password: ''
      },
      registerData: {
        username: '',
        password: ''
      }
    }
  },
  mounted() {
    if (this.token) {
      this.isAuthenticated = true
      this.loadConversations()
      this.setupAxiosInterceptor()
    }
  },
  methods: {
    setupAxiosInterceptor() {
      axios.interceptors.request.use(config => {
        if (this.token) {
          config.headers.Authorization = `Bearer ${this.token}`
        }
        return config
      })
    },
    
    async loadConversations() {
      try {
        const response = await axios.get('/api/v1/chat/list')
        this.conversations = response.data.data
        if (this.conversations.length > 0 && !this.currentConversation) {
          this.selectConversation(this.conversations[0])
        }
      } catch (error) {
        console.error('加载对话列表失败:', error)
      }
    },
    
    async createNewConversation() {
      try {
        const response = await axios.post('/api/v1/chat/new', {
          title: '新会话'
        })
        const newConv = {
          id: response.data.conversation_id,
          title: '新会话',
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString()
        }
        this.conversations.unshift(newConv)
        this.selectConversation(newConv)
        this.messages = []
      } catch (error) {
        console.error('创建对话失败:', error)
      }
    },
    
    selectConversation(conv) {
      this.currentConversation = conv
      this.loadChatHistory(conv.id)
    },
    
    async loadChatHistory(conversationId) {
      try {
        const response = await axios.get(`/api/v1/chat/${conversationId}/history`)
        this.messages = response.data.data
        this.scrollToBottom()
      } catch (error) {
        console.error('加载聊天历史失败:', error)
      }
    },
    
    async sendMessage() {
      if (!this.inputMessage.trim() || this.isLoading || !this.currentConversation) return
      
      const userMessage = this.inputMessage.trim()
      this.messages.push({
        role: 'user',
        content: userMessage
      })
      
      this.inputMessage = ''
      this.isLoading = true
      this.isTyping = true
      this.scrollToBottom()
      
      try {
        const response = await axios.post(`/api/v1/chat/${this.currentConversation.id}/message`, {
          message: userMessage
        })
        
        this.messages.push({
          role: 'assistant',
          content: response.data.response
        })
        
        // 刷新对话列表以更新最后更新时间
        this.loadConversations()
      } catch (error) {
        console.error('发送消息失败:', error)
        this.messages.push({
          role: 'assistant',
          content: '抱歉，服务暂时不可用，请稍后重试。'
        })
      } finally {
        this.isLoading = false
        this.isTyping = false
        this.scrollToBottom()
      }
    },
    
    async login() {
      try {
        const response = await axios.post('/api/v1/user/login', this.loginData)
        this.token = response.data.token
        localStorage.setItem('token', this.token)
        this.isAuthenticated = true
        this.showLoginModal = false
        this.setupAxiosInterceptor()
        this.loadConversations()
      } catch (error) {
        alert('登录失败: ' + (error.response?.data?.message || error.message))
      }
    },
    
    async register() {
      try {
        await axios.post('/api/v1/user/register', this.registerData)
        alert('注册成功，请登录')
        this.showRegisterModal = false
        this.showLoginModal = true
      } catch (error) {
        alert('注册失败: ' + (error.response?.data?.message || error.message))
      }
    },
    
    async logout() {
      try {
        await axios.post('/api/v1/user/logout')
      } catch (error) {
        console.error('退出失败:', error)
      } finally {
        localStorage.removeItem('token')
        this.isAuthenticated = false
        this.token = null
        this.conversations = []
        this.currentConversation = null
        this.messages = []
      }
    },
    
    scrollToBottom() {
      this.$nextTick(() => {
        const container = this.$refs.messagesContainer
        if (container) {
          container.scrollTop = container.scrollHeight
        }
      })
    }
  }
}
</script>