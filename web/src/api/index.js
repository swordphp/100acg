import axios from 'axios'

// 同源部署:SPA 与接口同一个 host,cookie 会话自动带上。
const http = axios.create({ baseURL: '/', withCredentials: true, timeout: 20000 })

// 后端鉴权失败返回 HTTP 401。把 errNo / errMsg 透传到错误对象,
// 并广播登录失效事件,由 main.js 统一跳转登录页(避免页面直接暴露 401)。
http.interceptors.response.use(
  (res) => res,
  (err) => {
    const body = err.response && err.response.data
    if (body && typeof body === 'object' && 'errNo' in body) {
      err.errNo = body.errNo
      err.message = body.errMsg || err.message
    }
    if (err.errNo === 401) {
      window.dispatchEvent(new CustomEvent('app:auth-expired'))
    }
    return Promise.reject(err)
  }
)

// 把表单对象编码成 application/x-www-form-urlencoded(后端用 PostForm 读取)
function form(obj) {
  const p = new URLSearchParams()
  Object.entries(obj || {}).forEach(([k, v]) => {
    if (v !== undefined && v !== null) p.append(k, v)
  })
  return p
}

// 统一拆包:errNo === 0 返回 data,否则抛出带 errMsg 的错误。
async function call(promise) {
  const res = await promise
  const body = res.data
  if (body && typeof body === 'object' && 'errNo' in body) {
    if (body.errNo !== 0) {
      const err = new Error(body.errMsg || '请求失败')
      err.errNo = body.errNo
      err.body = body
      throw err
    }
    return body.data
  }
  return body
}

export const api = {
  // ---- 安装向导 ----
  installStatus: () => call(http.get('/api/install/status')),
  install: (payload) => call(http.post('/api/install', payload)),

  // ---- 读者端公开接口 ----
  siteInfo: () => call(http.get('/api/siteinfo')),
  pubNotices: (page = 1) => call(http.get(`/api/notices/${page}`)),
  pubWorks: (page = 1) => call(http.get(`/api/works/${page}`)),
  pubWork: (id) => call(http.get(`/api/work/${id}`)),
  pubArticleList: (page = 1) => call(http.get(`/api/article/list/${page}`)),
  pubFeed: (page = 1) => call(http.get(`/api/feed/${page}`)),
  pubArticleInfo: (id) => call(http.get(`/api/article/info/${id}`)),
  pubTags: () => call(http.get('/api/tags')),
  pubTagArticles: (id) => call(http.get(`/api/tag/${id}/articles`)),
  pubAlbums: (page = 1) => call(http.get(`/api/albums/${page}`)),
  pubAlbum: (id) => call(http.get(`/api/album/${id}`)),
  pubGalleries: (limit = 0) => call(http.get('/api/galleries', { params: { limit } })),
  pubGallery: (id) => call(http.get(`/api/gallery/${id}`)),
  pubActivities: () => call(http.get('/api/activities')),
  pubActivity: (id) => call(http.get(`/api/activity/${id}`)),
  pubActivityWork: (id) => call(http.get(`/api/activity-work/${id}`)),
  pubMembers: () => call(http.get('/api/members')),
  pubComments: (articleId) => call(http.get(`/api/comments/article/${articleId}`)),

  // ---- 认证(读者 / 成员 / 管理员共用) ----
  authLogin: (email, password) => call(http.post('/api/auth/login', form({ email, password }))),
  authLogout: () => call(http.post('/api/auth/logout')),
  authMe: () => call(http.get('/api/auth/me')),
  authRegister: (data) => call(http.post('/api/auth/register', form(data))),
  joinRequest: (data) => call(http.post('/api/auth/join-request', form(data))),
  joinVerify: (token) => call(http.get('/api/auth/join-verify', { params: { token } })),
  authForgotPassword: (email) => call(http.post('/api/auth/forgot-password', form({ email }))),
  authResetPassword: (data) => call(http.post('/api/auth/reset-password', form(data))),
  authProfile: (data) => call(http.post('/api/auth/profile', form(data))),
  authPassword: (data) => call(http.post('/api/auth/password', form(data))),

  // ---- 成员:我的文章 / 评论 ----
  memberArticles: () => call(http.get('/api/member/articles')),

  // ---- 成员:作品投稿 ----
  memberWorks: () => call(http.get('/api/member/works')),
  memberWorkEdit: (id) => call(http.get(`/api/member/work/edit/${id}`)),
  memberWorkSave: (data) => call(http.post('/api/member/work/save', form(data))),
  memberWorkRemove: (id) => call(http.post('/api/member/work/remove', form({ id }))),
  memberWorkClaim: (id) => call(http.post('/api/member/work/claim', form({ id }))),
  memberGuaranteeWorks: () => call(http.get('/api/member/works/guarantee')),
  memberWorkGuaranteeReview: (id, status, note) => call(http.post('/api/member/work/guarantee-review', form({ id, status, note }))),
  memberWorkRemind: (id) => call(http.post('/api/member/work/remind', form({ id }))),
  memberDarkRoomStatus: () => call(http.get('/api/member/darkroom/status')),
  memberDarkRoomEnter: () => call(http.post('/api/member/darkroom/enter')),
  memberDarkRoomWorks: (page = 1) => call(http.get(`/api/member/darkroom/works/${page}`)),
  memberDarkRoomWork: (id) => call(http.get(`/api/member/darkroom/work/${id}`)),
  memberJoinRequests: () => call(http.get('/api/member/join-requests')),
  memberJoinApprove: (id) => call(http.post('/api/member/join-approve', form({ id }))),
  memberJoinReject: (id) => call(http.post('/api/member/join-reject', form({ id }))),
  memberArticleEdit: (id) => call(http.get(`/api/member/article/edit/${id}`)),
  memberArticleSave: (data) => call(http.post('/api/member/article/save', form(data))),
  memberArticleRemove: (id) => call(http.post('/api/member/article/remove', form({ id }))),
  memberTags: () => call(http.get('/api/member/tags')),
  memberAvatarPresets: () => call(http.get('/api/member/avatar-presets')),
  memberGalleries: () => call(http.get('/api/member/galleries')),
  memberGalleryEdit: (id) => call(http.get(`/api/member/gallery/${id}`)),
  memberGallerySave: (data) => call(http.post('/api/member/gallery/save', form(data))),
  memberGalleryRemove: (id) => call(http.post('/api/member/gallery/remove', form({ id }))),
  memberInvites: () => call(http.get('/api/member/invites')),
  memberInviteGenerate: () => call(http.post('/api/member/invite/generate')),
  addComment: (articleId, content) => call(http.post('/api/member/comment/add', form({ articleId, content }))),
  removeComment: (id) => call(http.post('/api/member/comment/remove', form({ id }))),

  // ---- 成员:文章互动 ----
  articleReact: (articleId, kind) => call(http.post('/api/member/article/react', form({ articleId, kind }))),
  articleGift: (articleId, giftType) => call(http.post('/api/member/article/gift', form({ articleId, giftType }))),

  // ---- 成员:活动报名 / 作品 / 投票 ----
  memberActivityState: (id) => call(http.get(`/api/member/activity/${id}`)),
  activitySignup: (activityId) => call(http.post('/api/member/activity/signup', form({ activityId }))),
  activityCancelSignup: (activityId) => call(http.post('/api/member/activity/cancel-signup', form({ activityId }))),
  activityWorkSave: (data) => call(http.post('/api/member/activity/work/save', form(data))),
  activityWorkRemove: (activityId) => call(http.post('/api/member/activity/work/remove', form({ activityId }))),
  activityVote: (activityId, workId) => call(http.post('/api/member/activity/vote', form({ activityId, workId }))),

  // ---- 七牛直传票据 ----
  uploadToken: (kind) => call(http.get('/api/upload/token', { params: kind ? { kind } : {} })),

  // ---- 管理端:会话 ----
  login: (email, password) => call(http.post('/admin/api/login', form({ email, password }))),
  logout: () => call(http.post('/admin/api/logout')),
  me: () => call(http.get('/admin/api/me')),

  // ---- 管理端:文章 ----
  adminArticles: (params) => call(http.get('/admin/api/articles', { params })),
  adminArticleEdit: (id) => call(http.get(`/admin/api/article/${id}`)),
  adminArticleSave: (data) => call(http.post('/admin/api/article/save', form(data))),
  adminArticleRemove: (id) => call(http.post('/admin/api/article/remove', form({ id }))),

  // ---- 管理端:公告(仅管理员) ----
  adminNotices: (params) => call(http.get('/admin/api/notices', { params })),
  adminNoticeEdit: (id) => call(http.get(`/admin/api/notice/${id}`)),
  adminNoticeSave: (data) => call(http.post('/admin/api/notice/save', form(data))),
  adminNoticeRemove: (id) => call(http.post('/admin/api/notice/remove', form({ id }))),
  adminNoticePin: (id, pinned) => call(http.post('/admin/api/notice/pin', form({ id, pinned }))),

  // ---- 管理端:社员作品审核 ----
  adminWorks: (params) => call(http.get('/admin/api/works', { params })),
  adminWork: (id) => call(http.get(`/admin/api/work/${id}`)),
  adminWorkReview: (id, status, note) => call(http.post('/admin/api/work/review', form({ id, status, note }))),
  adminWorkRemove: (id) => call(http.post('/admin/api/work/remove', form({ id }))),

  // ---- 管理端:图集 ----
  adminGalleries: () => call(http.get('/admin/api/galleries')),
  adminGallery: (id) => call(http.get(`/admin/api/gallery/${id}`)),
  adminGallerySave: (data) => call(http.post('/admin/api/gallery/save', form(data))),
  adminGalleryRemove: (id) => call(http.post('/admin/api/gallery/remove', form({ id }))),

  // ---- 管理端:标签 ----
  adminTags: () => call(http.get('/admin/api/tags')),
  adminTagAdd: (tagName) => call(http.post('/admin/api/tag/add', form({ tagName }))),
  adminTagRemove: (id) => call(http.post('/admin/api/tag/remove', form({ id }))),

  // ---- 管理端:专辑 ----
  adminAlbums: (params) => call(http.get('/admin/api/albums', { params })),
  adminAlbum: (id) => call(http.get(`/admin/api/album/${id}`)),
  adminAlbumSave: (data) => call(http.post('/admin/api/album/save', form(data))),

  // ---- 管理端:活动 ----
  adminActivities: (params) => call(http.get('/admin/api/activities', { params })),
  adminActivitySave: (data) => call(http.post('/admin/api/activity/save', form(data))),
  adminActivityRemove: (id) => call(http.post('/admin/api/activity/remove', form({ id }))),

  // ---- 管理端:用户 / 设置 ----
  adminUsers: () => call(http.get('/admin/api/users')),
  adminUserCreate: (data) => call(http.post('/admin/api/user/create', form(data))),
  adminUserRole: (id, role) => call(http.post('/admin/api/user/role', form({ id, role }))),
  adminUserDarkRoom: (id, inDarkRoom) => call(http.post('/admin/api/user/darkroom', form({ id, in: inDarkRoom ? '1' : '0' }))),
  adminUserResetPassword: (id) => call(http.post('/admin/api/user/reset-password', form({ id }))),
  adminUserRemove: (id) => call(http.post('/admin/api/user/remove', form({ id }))),
  adminSiteConfig: () => call(http.get('/admin/api/siteconfig')),
  adminSiteConfigSave: (data) => call(http.post('/admin/api/siteconfig', form(data))),
  adminSysConfig: () => call(http.get('/admin/api/sysconfig')),
  adminSysConfigSave: (data) => call(http.post('/admin/api/sysconfig', form(data))),
  adminSettings: () => call(http.get('/admin/api/settings')),
  adminSetting: (id) => call(http.get('/admin/api/setting', { params: { id } })),
  adminSettingAdd: (data) => call(http.post('/admin/api/setting/add', form(data))),
  adminSettingSave: (data) => call(http.post('/admin/api/setting/save', form(data))),
  adminSettingRemove: (id) => call(http.post('/admin/api/setting/remove', form({ id }))),

  // ---- 上传(后端转发,兜底) ----
  async upload(file, filename) {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('filename', filename || file.name)
    // 走成员上传接口:登录成员即可,避免普通成员在后台接口上拿到 401/403
    const data = await call(http.post('/api/member/upload', fd))
    return data.viewUrl
  },
}

export default api
