/**
 * 对外接口，见 README「API 文档」
 * - 调用类接口返回 Promise；登记类接口（on*）同步返回取消函数
 * - 文字原样显示，由应用自己翻译
 */
import { appToken, call, listen, listenerCount, ready as connect } from "./client"
import { DooTaskError } from "./errors"
import type {
  AddTaskParams,
  CapsuleMenu,
  CapsulePosition,
  DialogConfirmCheckOptions,
  DialogConfirmCheckResult,
  DialogInputOptions,
  DialogOptions,
  Env,
  Language,
  MeetingParams,
  OpenAIParams,
  OpenWindowOptions,
  Presentation,
  Rect,
  RequestOptions,
  SafeArea,
  SelectedIds,
  SelectedImage,
  SelectImageOptions,
  SelectUsersOptions,
  SystemInfo,
  Theme,
  UserBasic,
  UserInfo,
} from "./types"

async function state<T>(name: string): Promise<T> {
  return (await connect()).state[name] as T
}

// ---------- 环境 ----------

/** 等待握手完成。不在 DooTask 里时抛 unsupported；协议版本不一致时抛 version_mismatch */
export async function ready(): Promise<Env> {
  return { ...(await connect()).env }
}

/** 是否运行在 DooTask 里，不抛错 */
export async function isHosted(): Promise<boolean> {
  try {
    await connect()
    return true
  } catch {
    return false
  }
}

export async function getEnv(): Promise<Env> {
  return ready()
}

/** 当前环境支持的接口名列表 */
export async function capabilities(): Promise<string[]> {
  return [...(await connect()).capabilities]
}

/** 某个接口能不能用，name 是接口名，比如 "popout"、"toast.success" */
export async function isSupported(name: string): Promise<boolean> {
  try {
    return (await connect()).capabilities.includes(name)
  } catch {
    return false
  }
}

export async function getSystemInfo(): Promise<SystemInfo> {
  return { ...(await state<SystemInfo>("system")) }
}

export function getTheme(): Promise<Theme> {
  return state<Theme>("theme")
}

export function onThemeChange(cb: (theme: Theme) => void): () => void {
  return listen("theme", cb)
}

export function getLanguage(): Promise<Language> {
  return state<Language>("language")
}

export async function getLanguageList(): Promise<Record<Language, string>> {
  return { ...(await state<Record<Language, string>>("languageList")) }
}

export function onLanguageChange(cb: (language: Language) => void): () => void {
  return listen("language", cb)
}

export async function getSafeArea(): Promise<SafeArea> {
  return { top: 0, bottom: 0, ...(await state<SafeArea | null>("safe_area")) }
}

export function onSafeAreaChange(cb: (area: SafeArea) => void): () => void {
  return listen("safe_area", cb)
}

// ---------- 身份和请求 ----------

/** 应用令牌，调用应用自己的后端时放在 Authorization: Bearer 里。每次请求时取，不要长期保存 */
export function getAppToken(): Promise<string> {
  return appToken()
}

export function getUserInfo(): Promise<UserInfo> {
  return call("getUserInfo")
}

export function fetchUsers(ids: number[]): Promise<UserBasic[]> {
  return call("fetchUsers", ids)
}

/** 调用主程序接口，返回接口的 data。只能调用 permissions 里声明过的接口 */
export function request<T = any>(path: string, options: RequestOptions = {}): Promise<T> {
  return call("request", path, { ...options, method: options.method === "POST" ? "post" : "get" })
}

// ---------- 界面 ----------

export const toast = {
  success: (text: string): Promise<void> => call("toast.success", text),
  error: (text: string): Promise<void> => call("toast.error", text),
  warning: (text: string): Promise<void> => call("toast.warning", text),
  info: (text: string): Promise<void> => call("toast.info", text),
}

export const dialog = {
  alert: (options: DialogOptions): Promise<void> => call("dialog.alert", options),
  info: (options: DialogOptions): Promise<void> => call("dialog.info", options),
  success: (options: DialogOptions): Promise<void> => call("dialog.success", options),
  warning: (options: DialogOptions): Promise<void> => call("dialog.warning", options),
  error: (options: DialogOptions): Promise<void> => call("dialog.error", options),
  /** 确定返回 true，取消返回 false */
  confirm: async (options: DialogOptions): Promise<boolean> => (await call("dialog.confirm", options)) === true,
  /** 带复选框的确认框：返回 {confirmed, checked}（取消时 checked 恒为 false）；旧版 DooTask 不支持时抛 unsupported，可先用 isSupported("dialog.confirmCheck") 判断 */
  confirmCheck: async (options: DialogConfirmCheckOptions): Promise<DialogConfirmCheckResult> => {
    const res = await call<{ confirmed?: boolean; checked?: boolean }>("dialog.confirmCheck", options)
    const confirmed = res?.confirmed === true
    return { confirmed, checked: confirmed && res?.checked === true }
  },
  /** 输入弹窗：确定返回输入值，取消返回 null；旧版 DooTask 不支持时抛 unsupported，可先用 isSupported("dialog.input") 判断 */
  input: async (options: DialogInputOptions = {}): Promise<string | null> => {
    const res = await call<string | null>("dialog.input", options)
    return typeof res === "string" ? res : null
  },
}

/** 选人，用户关掉选择器时抛 cancelled */
export function selectUsers(options: SelectUsersOptions = {}): Promise<SelectedIds> {
  return call("selectUsers", options)
}

/** 选一张图片：在图片空间里点选上传过的，或上传新图片；用户关掉时抛 cancelled */
export function selectImage(options: SelectImageOptions = {}): Promise<SelectedImage> {
  return call("selectImage", options)
}

export function previewImage(urls: string | string[], index = 0): Promise<void> {
  return call("previewImage", Array.isArray(urls) ? urls : [urls], index)
}

export function download(url: string): Promise<void> {
  return call("download", url)
}

// ---------- 操作主程序 ----------

export function openTask(id: number): Promise<void> {
  return call("openTask", id)
}

export function addTask(params: AddTaskParams = {}): Promise<void> {
  return call("addTask", params)
}

export function openDialog(id: number): Promise<void> {
  return call("openDialog", id)
}

export function openDialogWithUser(userid: number): Promise<void> {
  return call("openDialogWithUser", userid)
}

/** 打开用户卡片（资料、发消息等），旧版 DooTask 没有时抛 unsupported，可先用 isSupported("openUserCard") 判断 */
export function openUserCard(userid: number): Promise<void> {
  return call("openUserCard", userid)
}

export function createGroup(userids: number[]): Promise<void> {
  return call("createGroup", userids)
}

export function startMeeting(params: MeetingParams = {}): Promise<void> {
  return call("startMeeting", params)
}

export function joinMeeting(): Promise<void> {
  return call("joinMeeting")
}

export function openSearch(keyword?: string): Promise<void> {
  return call("openSearch", keyword)
}

export function openAI(params: OpenAIParams = {}): Promise<void> {
  return call("openAI", params)
}

/** 打开某个应用的窗口入口，key 是 menu_items 的 key，query 拼到地址上 */
export function openApp(appid: string, key: string, query?: Record<string, string | number | boolean>): Promise<void> {
  return call("openApp", appid, key, query)
}

/** 读 DooTask 的偏好设置，目前只有 ai.float_button */
export function getHostPreference<T = any>(key: string): Promise<T> {
  return call("getHostPreference", key)
}

export function setHostPreference(key: string, value: any): Promise<void> {
  return call("setHostPreference", key, value)
}

export function getTaskFields(taskId: number): Promise<Record<string, any>> {
  return call("getTaskFields", taskId)
}

export function setTaskFields(taskId: number, values: Record<string, any>): Promise<void> {
  return call("setTaskFields", taskId, values)
}

// ---------- 窗口 ----------

export function close(): Promise<void> {
  return call("close")
}

/**
 * 关闭前询问：cb 返回 false 或一段提示文字时，DooTask 弹确认框，用户选「关闭」才关；
 * 返回其他值、抛错、2 秒内没回复都直接关闭。应用自己调用 close() 不会问
 * 第一个登记时告诉 DooTask 关闭前要问，全部取消后告诉它不用问了
 */
export function onBeforeClose(cb: () => boolean | string | void | Promise<boolean | string | void>): () => void {
  const first = listenerCount("before_close") === 0
  const off = listen("before_close", cb)
  if (first) {
    call("sdk.onBeforeClose", true).catch(error => console.error("[dootask]", error))
  }
  return () => {
    off()
    if (listenerCount("before_close") === 0) {
      call("sdk.onBeforeClose", false).catch(error => console.error("[dootask]", error))
    }
  }
}

export interface NativeBackOptions {
  /** 侧滑返回时画返回指示器（iOS App、手机浏览器；Android 系统自己画），默认 true */
  indicator?: boolean
}

/** 返回从哪来：escape 是电脑上按 Esc，back 是返回键、侧滑、浏览器返回、导航栏返回 */
export type NativeBackSource = "escape" | "back"

export interface NativeBackEvent {
  /** 返回从哪来；旧版 DooTask 不带，按 back 算 */
  source: NativeBackSource
}

const nativeBackHandlers: { cb: (event: NativeBackEvent) => void, indicator: boolean }[] = []
let stopNativeBack: (() => void) | null = null
/** 上次告诉 DooTask 的 indicator，没登记时为 null */
let sentIndicator: boolean | null = null

/** 按最后登记的告诉 DooTask：没登记时 false，否则 {indicator} */
function syncNativeBack() {
  const indicator = nativeBackHandlers[nativeBackHandlers.length - 1]?.indicator ?? null
  if (indicator === sentIndicator) {
    return
  }
  sentIndicator = indicator
  call("sdk.onNativeBack", indicator === null ? false : { indicator }).catch(error => console.error("[dootask]", error))
}

/**
 * 返回（Android 返回键、iOS 侧滑、导航栏返回、手机浏览器返回、电脑上按 Esc）交给应用：登记期间返回不再离开应用，
 * 而是调用最后登记的 cb（后进先出）；全部取消后恢复默认（离开，应用转到后台；电脑上整页打开时按 Esc 不离开）
 * 应用里按 Esc 时，应用自己没处理（preventDefault、stopPropagation）且焦点不在输入框里，才算返回
 * options.indicator（默认 true）：侧滑时跟手画返回指示器，以最后登记的为准
 * cb 收到 {source}：escape 是按 Esc，back 是其余返回；可以只让 Esc 关弹层、不退页面
 */
export function onNativeBack(cb: (event: NativeBackEvent) => void, options: NativeBackOptions = {}): () => void {
  const handler = { cb, indicator: options.indicator !== false }
  nativeBackHandlers.push(handler)
  if (!stopNativeBack) {
    stopNativeBack = listen("native_back", (data?: { source?: unknown }) => {
      const source: NativeBackSource = data?.source === "escape" ? "escape" : "back"
      try {
        nativeBackHandlers[nativeBackHandlers.length - 1]?.cb({ source })
      } catch (error) {
        console.error("[dootask]", error)
      }
    })
  }
  syncNativeBack()
  return () => {
    const index = nativeBackHandlers.indexOf(handler)
    if (index < 0) {
      return
    }
    nativeBackHandlers.splice(index, 1)
    if (nativeBackHandlers.length === 0 && stopNativeBack) {
      stopNativeBack()
      stopNativeBack = null
    }
    syncNativeBack()
  }
}

/** 弹出到浏览器新标签或桌面客户端的独立窗口，要求入口配置了 popout: true */
export function popout(): Promise<void> {
  return call("popout")
}

/** 打开一个外部窗口：桌面客户端里是独立窗口，其他端是浏览器新标签 */
export function openWindow(url: string, options: OpenWindowOptions = {}): Promise<void> {
  if (!/^https?:\/\//i.test(url)) {
    return Promise.reject(new DooTaskError("invalid_args", "url must be an absolute http(s) address"))
  }
  return call("openWindow", url, options)
}

export function getPresentation(): Promise<Presentation> {
  return call("getPresentation")
}

export function onPresentationChange(cb: (presentation: Presentation) => void): () => void {
  return listen("presentation", cb)
}

/** 胶囊的位置和大小，沉浸式页面用来给胶囊留位置；非沉浸式（胶囊在 DooTask 的标题栏里）和外部页面全为 0 */
export async function getCapsuleRect(): Promise<Rect> {
  return { top: 0, right: 0, width: 0, height: 0, ...(await state<Rect | null>("capsule")) }
}

/** 胶囊位置变了：换打开方式（整页 / 窗口）、转屏、安全距离变化 */
export function onCapsuleChange(cb: (rect: Rect) => void): () => void {
  return listen("capsule", cb)
}

/**
 * 临时改胶囊位置（只对沉浸式页面生效），移动有过渡动画；传 null 恢复默认位置，返回实际位置
 * 数值不限，超出页面时贴边；换打开方式、转屏、重新加载后自动恢复默认，应用里换页要自己传 null 恢复
 */
export function setCapsulePosition(position: CapsulePosition | null): Promise<Rect> {
  return call("setCapsulePosition", position)
}

/** 替换胶囊「···」里应用自己的菜单项 */
export function setCapsuleMenus(menus: CapsuleMenu[]): Promise<void> {
  return call("setCapsuleMenus", menus)
}

export function onCapsuleMenu(cb: (value: string) => void): () => void {
  return listen("capsule.menu", data => cb(String(data?.value ?? "")))
}
