package dootask

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ------------------------------------------------------------------------------------------
// 基础结构定义
// ------------------------------------------------------------------------------------------

// Client DooTask客户端类
type Client struct {
	token     string
	server    string
	version   string
	appid     string
	secret    string
	cache     map[string]UserCache
	cacheTime time.Duration
	timeout   time.Duration
}

// ClientOption 客户端选项
type ClientOption func(*Client)

// Response 基础响应结构
type Response[T any] struct {
	Ret  int    `json:"ret"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

// ResponsePaginate 分页数据
type ResponsePaginate[T any] struct {
	CurrentPage int     `json:"current_page"`
	Data        []T     `json:"data"`
	NextPageUrl *string `json:"next_page_url"`
	Path        string  `json:"path"`
	PerPage     any     `json:"per_page"` // 可能是 int 或 string
	PrevPageUrl *string `json:"prev_page_url"`
	To          any     `json:"to"` // 可能是 int 或 string
	Total       int     `json:"total"`
}

// UserCache 用户缓存
type UserCache struct {
	User      UserInfo
	ExpiresAt time.Time
}

// ------------------------------------------------------------------------------------------
// 用户相关结构体
// ------------------------------------------------------------------------------------------

// UserInfo 用户信息
type UserInfo struct {
	UserID         uint     `json:"userid"`          // 用户ID
	Identity       []string `json:"identity"`        // 身份
	Email          string   `json:"email"`           // 邮箱
	Nickname       string   `json:"nickname"`        // 昵称
	Profession     string   `json:"profession"`      // 职业
	UserImg        string   `json:"userimg"`         // 头像
	Bot            int      `json:"bot"`             // 是否机器人
	Department     []int    `json:"department"`      // 部门
	DepartmentName string   `json:"department_name"` // 部门名称
}

// UserBasic 用户基础信息
type UserBasic struct {
	UserID         uint   `json:"userid"`          // 用户ID
	Email          string `json:"email"`           // 邮箱
	Nickname       string `json:"nickname"`        // 昵称
	Profession     string `json:"profession"`      // 职业
	UserImg        string `json:"userimg"`         // 头像
	Bot            int    `json:"bot"`             // 是否机器人
	Online         bool   `json:"online"`          // 是否在线
	Department     []int  `json:"department"`      // 部门
	DepartmentName string `json:"department_name"` // 部门名称
}

// Department 部门信息
type Department struct {
	ID          int    `json:"id"`           // 部门ID
	Name        string `json:"name"`         // 部门名称
	ParentID    int    `json:"parent_id"`    // 父部门ID
	OwnerUserID uint   `json:"owner_userid"` // 负责人ID
}

// ------------------------------------------------------------------------------------------
// 机器人相关结构体
// ------------------------------------------------------------------------------------------

// Bot 机器人信息
type Bot struct {
	ID         int    `json:"id"`          // 机器人ID
	Name       string `json:"name"`        // 机器人名称
	Avatar     string `json:"avatar"`      // 机器人头像
	ClearDay   int    `json:"clear_day"`   // 清理天数
	WebhookURL string `json:"webhook_url"` // Webhook地址
}

// BotListResponse 机器人列表响应
type BotListResponse struct {
	List []Bot `json:"list"` // 机器人列表
}

// GetBotRequest 获取机器人请求
type GetBotRequest struct {
	ID int `json:"id"` // 必填：机器人ID
}

// CreateBotRequest 创建机器人请求
type CreateBotRequest struct {
	Name       string `json:"name"`        // 必填：机器人名称
	Avatar     string `json:"avatar"`      // 可选：机器人头像
	ClearDay   int    `json:"clear_day"`   // 可选：清理天数
	WebhookURL string `json:"webhook_url"` // 可选：Webhook地址
	Session    int    `json:"session"`     // 可选：是否开启会话功能，0: 不开启，1: 开启
}

// EditBotRequest 编辑机器人请求
type EditBotRequest struct {
	ID         int    `json:"id"`          // 必填：机器人ID
	Name       string `json:"name"`        // 可选：机器人名称
	Avatar     string `json:"avatar"`      // 可选：机器人头像
	ClearDay   int    `json:"clear_day"`   // 可选：清理天数
	WebhookURL string `json:"webhook_url"` // 可选：Webhook地址
}

// DeleteBotRequest 删除机器人请求
type DeleteBotRequest struct {
	ID     int    `json:"id"`     // 必填：机器人ID
	Remark string `json:"remark"` // 必填：删除备注
}

// ------------------------------------------------------------------------------------------
// 消息相关结构体
// ------------------------------------------------------------------------------------------

// SendMessageRequest 消息
type SendMessageRequest struct {
	DialogID   int    `json:"dialog_id"`   // 必填：对话ID
	Text       string `json:"text"`        // 必填：消息内容
	TextType   string `json:"text_type"`   // 可选：消息类型，可选值：md、text
	Silence    bool   `json:"silence"`     // 可选：是否静默，可选值：true、false，默认 false
	ReplyID    int    `json:"reply_id"`    // 可选：回复消息ID
	ReplyCheck string `json:"reply_check"` // 可选：回复检查，可选值：yes、no，默认 no
	UpdateID   int    `json:"update_id"`   // 可选：更新消息ID（优先大于 reply_id）
	UpdateMark string `json:"update_mark"` // 可选：是否更新标记，可选值：yes、no，默认 yes
}

// SendMessageToUserRequest 发送消息到用户
type SendMessageToUserRequest struct {
	UserID   int    `json:"userid"`    // 必填：用户ID，发送给指定用户
	Text     string `json:"text"`      // 必填：消息内容
	TextType string `json:"text_type"` // 可选：消息类型，可选值：md、text
	Silence  bool   `json:"silence"`   // 可选：是否静默，可选值：true、false，默认 false
}

// SendBotMessageRequest 发送机器人消息
type SendBotMessageRequest struct {
	UserID  int    `json:"userid"`   // 必填：用户ID，发送给指定用户
	Text    string `json:"text"`     // 必填：消息内容，支持 markdown 格式
	BotType string `json:"bot_type"` // 可选：机器人类型，可选值：system-msg、task-alert、check-in、approval-alert、meeting-alert、xxxxxx（自定义机器人，6-20个字符）
	BotName string `json:"bot_name"` // 可选：机器人名称，当 bot_type 为 xxxxxx 时有效
	Silence bool   `json:"silence"`  // 可选：是否静默，可选值：true、false，默认 false
}

// SendAnonymousMessageRequest 发送匿名消息
type SendAnonymousMessageRequest struct {
	UserID int    `json:"userid"` // 必填：用户ID，发送给指定用户
	Text   string `json:"text"`   // 必填：消息内容
}

// SendStreamMessageRequest 通知成员监听消息
type SendStreamMessageRequest struct {
	UserID    int    `json:"userid"`     // 必填：通知会员ID
	StreamURL string `json:"stream_url"` // 必填：流动消息地址
	Source    string `json:"source"`     // 可选：消息来源，默认 api
}

// SendNoticeMessageRequest 发送通知
type SendNoticeMessageRequest struct {
	DialogID  int    `json:"dialog_id"`  // 必填：对话ID（存在dialog_ids时无效）
	DialogIDs string `json:"dialog_ids"` // 可选：对话ID列表，多个对话ID用逗号分隔
	Notice    string `json:"notice"`     // 必填：通知内容（最长500字）
	Silence   bool   `json:"silence"`    // 可选：是否静默发送，默认 false
	Source    string `json:"source"`     // 可选：消息来源，默认 api
}

// TemplateContent 模板内容
type TemplateContent struct {
	Content string `json:"content"` // 内容（最长300个字）
	Style   string `json:"style"`   // 样式（最长300个字）
}

// SendTemplateMessageRequest 发送模板消息
type SendTemplateMessageRequest struct {
	DialogID  int               `json:"dialog_id"`  // 必填：对话ID（存在dialog_ids时无效）
	DialogIDs string            `json:"dialog_ids"` // 可选：对话ID列表，多个对话ID用逗号分隔
	Content   []TemplateContent `json:"content"`    // 必填：模板消息（JSON格式）
	Title     string            `json:"title"`      // 可选：模板标题（留空从模板消息第一个内容提取）
	Silence   bool              `json:"silence"`    // 可选：是否静默发送，默认 false
	Source    string            `json:"source"`     // 可选：消息来源，默认 api
}

// ConvertWebhookMessageRequest 转换webhook消息请求
type ConvertWebhookMessageRequest struct {
	Msg string `json:"msg"` // 必填：消息内容
}

// ConvertWebhookMessageResponse 转换webhook消息响应
type ConvertWebhookMessageResponse struct {
	Msg string `json:"msg"` // 转换后的消息内容
}

// DialogMessage 对话消息
type DialogMessage struct {
	ID         int           `json:"id"`          // 消息ID
	DialogID   int           `json:"dialog_id"`   // 对话ID
	UserID     int           `json:"userid"`      // 用户ID
	Bot        int           `json:"bot"`         // 是否机器人
	CreatedAt  string        `json:"created_at"`  // 创建时间
	Type       string        `json:"type"`        // 消息类型
	MType      string        `json:"mtype"`       // 消息媒体类型
	Msg        any           `json:"msg"`         // 消息内容
	ReplyID    int           `json:"reply_id"`    // 回复消息ID
	ReplyNum   int           `json:"reply_num"`   // 回复数量
	ForwardID  int           `json:"forward_id"`  // 转发消息ID
	ForwardNum int           `json:"forward_num"` // 转发数量
	Tag        int           `json:"tag"`         // 标签
	Todo       int           `json:"todo"`        // 待办
	Read       int           `json:"read"`        // 已读人数
	Send       int           `json:"send"`        // 发送人数
	ReadAt     *string       `json:"read_at"`     // 已读时间
	Mention    int           `json:"mention"`     // 提及
	Dot        int           `json:"dot"`         // 点标记
	Emoji      []interface{} `json:"emoji"`       // 表情回应
	Link       int           `json:"link"`        // 链接
	Modify     int           `json:"modify"`      // 修改标记
	Percentage int           `json:"percentage"`  // 百分比
}

// DialogMessageListResponse 消息列表响应
type DialogMessageListResponse struct {
	List   []DialogMessage `json:"list"`   // 消息列表
	Time   int64           `json:"time"`   // 时间戳
	Dialog DialogInfo      `json:"dialog"` // 对话信息
	Todo   []interface{}   `json:"todo"`   // 待办列表
	Top    *interface{}    `json:"top"`    // 置顶消息ID
}

// MessageSearchItem 消息搜索结果项（/api/search/message 默认 message 模式返回的单条消息）
type MessageSearchItem struct {
	ID             int    `json:"id"`              // 消息ID
	MsgID          int    `json:"msg_id"`          // 消息ID
	DialogID       int    `json:"dialog_id"`       // 对话ID
	UserID         int    `json:"userid"`          // 发送者ID
	Type           string `json:"type"`            // 消息类型
	Msg            any    `json:"msg"`             // 消息内容
	CreatedAt      string `json:"created_at"`      // 创建时间
	Relevance      any    `json:"relevance"`       // 相关度
	ContentPreview string `json:"content_preview"` // 内容预览
}

// TodoItem 消息待办记录（/api/dialog/msg/todolist 返回的单条记录）
type TodoItem struct {
	ID        int    `json:"id"`         // 待办数据ID（用于 msg done）
	DialogID  int    `json:"dialog_id"`  // 对话ID
	MsgID     int    `json:"msg_id"`     // 消息ID
	UserID    int    `json:"userid"`     // 接收会员ID
	DoneAt    string `json:"done_at"`    // 完成时间（空表示未完成）
	RemindAt  string `json:"remind_at"`  // 提醒时间
	CreatedAt string `json:"created_at"` // 创建时间
}

// GetMessageListRequest 获取消息列表请求
type GetMessageListRequest struct {
	DialogID   int    `json:"dialog_id"`   // 必填：对话ID
	MsgID      int    `json:"msg_id"`      // 可选：消息ID
	PositionID int    `json:"position_id"` // 可选：位置ID
	PrevID     int    `json:"prev_id"`     // 可选：前一个消息ID
	NextID     int    `json:"next_id"`     // 可选：下一个消息ID
	MsgType    string `json:"msg_type"`    // 可选：消息类型(tag/todo/link/text/image/file/record/meeting)
	Take       int    `json:"take"`        // 可选：获取数量，默认50，最大100
}

// SearchMessageRequest 搜索消息请求（/api/search/message）
type SearchMessageRequest struct {
	Key      string `json:"key"`       // 必填：搜索关键词
	DialogID int    `json:"dialog_id"` // 可选：限定对话ID（0 表示全局搜索）
	Take     int    `json:"take"`      // 可选：返回数量，默认20，最大50
}

// GetMessageRequest 获取单个消息请求
type GetMessageRequest struct {
	MsgID int `json:"msg_id"` // 必填：消息ID
}

// WithdrawMessageRequest 撤回消息请求
type WithdrawMessageRequest struct {
	MsgID int `json:"msg_id"` // 必填：消息ID
}

// ForwardMessageRequest 转发消息请求
type ForwardMessageRequest struct {
	MsgID        int    `json:"msg_id"`        // 必填：消息ID
	DialogIDs    []int  `json:"dialogids"`     // 可选：目标对话ID列表
	UserIDs      []int  `json:"userids"`       // 可选：目标用户ID列表
	ShowSource   int    `json:"show_source"`   // 可选：是否显示来源，1显示，0不显示
	LeaveMessage string `json:"leave_message"` // 可选：留言
}

// ToggleMessageTodoRequest 切换消息待办请求
type ToggleMessageTodoRequest struct {
	MsgID   int    `json:"msg_id"`  // 必填：消息ID
	Type    string `json:"type"`    // 可选：类型(all/指定用户)，默认all
	UserIDs []int  `json:"userids"` // 可选：用户ID列表，当type不为all时使用
}

// MarkMessageDoneRequest 标记消息完成请求
type MarkMessageDoneRequest struct {
	ID int `json:"id"` // 必填：待办数据ID（来自 msg/todolist 的 id，非消息ID）
}

// ------------------------------------------------------------------------------------------
// 对话相关结构体
// ------------------------------------------------------------------------------------------

// DialogOpenUserResponse 打开用户对话响应数据
type DialogOpenUserResponse struct {
	DialogUser DialogUserResponse `json:"dialog_user"`
}

// DialogUserResponse 对话用户信息
type DialogUserResponse struct {
	DialogID int `json:"dialog_id"`
	UserID   int `json:"userid"`
	Bot      int `json:"bot"`
}

// DialogInfo 对话信息
type DialogInfo struct {
	ID         int    `json:"id"`          // 会话ID
	Type       string `json:"type"`        // 会话类型
	GroupType  string `json:"group_type"`  // 群组类型
	Name       string `json:"name"`        // 会话名称
	Avatar     string `json:"avatar"`      // 会话头像
	OwnerID    int    `json:"owner_id"`    // 群主ID
	CreatedAt  string `json:"created_at"`  // 创建时间
	UpdatedAt  string `json:"updated_at"`  // 更新时间
	LastAt     string `json:"last_at"`     // 最后活跃时间
	MarkUnread int    `json:"mark_unread"` // 标记未读
	Silence    int    `json:"silence"`     // 静默
	Hide       int    `json:"hide"`        // 是否隐藏
	Color      string `json:"color"`       // 颜色
	Unread     int    `json:"unread"`      // 未读数
	UnreadOne  int    `json:"unread_one"`  // 单聊未读数
	Mention    int    `json:"mention"`     // @消息数
	MentionIDs []int  `json:"mention_ids"` // @用户ID列表
	People     int    `json:"people"`      // 总人数
	PeopleUser int    `json:"people_user"` // 用户人数
	PeopleBot  int    `json:"people_bot"`  // 机器人数量
	TodoNum    int    `json:"todo_num"`    // 待办数量
	LastMsg    any    `json:"last_msg"`    // 最后一条消息（结构体或map，具体类型视接口返回）
	Pinyin     string `json:"pinyin"`      // 拼音
	Bot        int    `json:"bot"`         // 机器人所有者
	TopAt      string `json:"top_at"`      // 置顶时间
}

// DialogMember 会话成员信息
type DialogMember struct {
	ID       int    `json:"id"`        // 会话成员ID
	DialogID int    `json:"dialog_id"` // 会话ID
	UserID   int    `json:"userid"`    // 用户ID
	Nickname string `json:"nickname"`  // 昵称
	Email    string `json:"email"`     // 邮箱
	UserImg  string `json:"userimg"`   // 头像
	Bot      int    `json:"bot"`       // 是否机器人
	Online   bool   `json:"online"`    // 是否在线
}

// TimeRangeRequest 时间范围请求参数
type TimeRangeRequest struct {
	TimeRange string `json:"timerange"` // 可选：时间范围，例如：1752711205,1751776557，表示时间戳范围
	Page      int    `json:"page"`      // 可选：当前页，默认1
	PageSize  int    `json:"pagesize"`  // 可选：每页显示数量，默认50，最大100
}

// SearchDialogRequest 搜索会话请求
type SearchDialogRequest struct {
	Key string `json:"key"` // 必填：搜索关键词
}

// GetDialogRequest 获取单个会话请求
type GetDialogRequest struct {
	DialogID int `json:"dialog_id"` // 必填：对话ID
}

// GetDialogUserRequest 获取会话成员请求
type GetDialogUserRequest struct {
	DialogID int `json:"dialog_id"` // 必填：会话ID
	GetUser  int `json:"getuser"`   // 可选：获取会员详情（1: 返回会员昵称、邮箱等基本信息，0: 默认不返回）
}

// ------------------------------------------------------------------------------------------
// 群组相关结构体
// ------------------------------------------------------------------------------------------

// CreateGroupRequest 创建群组请求
type CreateGroupRequest struct {
	Avatar   string `json:"avatar"`    // 可选：群头像
	ChatName string `json:"chat_name"` // 可选：群名称
	UserIDs  []int  `json:"userids"`   // 必填：群成员ID列表
}

// EditGroupRequest 修改群组请求
type EditGroupRequest struct {
	DialogID int    `json:"dialog_id"` // 必填：会话ID
	Avatar   string `json:"avatar"`    // 可选：群头像
	ChatName string `json:"chat_name"` // 可选：群名称
	Admin    int    `json:"admin"`     // 可选：系统管理员操作（1：只判断是不是系统管理员，否则判断是否群管理员）
}

// AddGroupUserRequest 添加群成员请求
type AddGroupUserRequest struct {
	DialogID int   `json:"dialog_id"` // 必填：会话ID
	UserIDs  []int `json:"userids"`   // 必填：新增的群成员ID列表
}

// RemoveGroupUserRequest 移除群成员请求
type RemoveGroupUserRequest struct {
	DialogID int   `json:"dialog_id"` // 必填：会话ID
	UserIDs  []int `json:"userids"`   // 可选：移出的群成员ID列表，留空表示自己退出
}

// TransferGroupRequest 转让群组请求
type TransferGroupRequest struct {
	DialogID   int    `json:"dialog_id"`   // 必填：会话ID
	UserID     int    `json:"userid"`      // 必填：新的群主ID
	CheckOwner string `json:"check_owner"` // 可选：转让验证，yes-需要验证，no-不需要验证
	Key        string `json:"key"`         // 可选：密钥（APP_KEY）
}

// DisbandGroupRequest 解散群组请求
type DisbandGroupRequest struct {
	DialogID int `json:"dialog_id"` // 必填：会话ID
}

// ------------------------------------------------------------------------------------------
// 项目管理相关结构体
// ------------------------------------------------------------------------------------------

// Project 项目信息
type Project struct {
	ID          int    `json:"id"`           // 项目ID
	Name        string `json:"name"`         // 项目名称
	Desc        string `json:"desc"`         // 项目描述
	UserID      int    `json:"userid"`       // 创建者ID
	DialogID    int    `json:"dialog_id"`    // 对话ID
	ArchivedAt  string `json:"archived_at"`  // 归档时间
	CreatedAt   string `json:"created_at"`   // 创建时间
	UpdatedAt   string `json:"updated_at"`   // 更新时间
	Owner       int    `json:"owner"`        // 是否项目负责人
	OwnerUserID int    `json:"owner_userid"` // 项目负责人ID
	Personal    int    `json:"personal"`     // 是否个人项目
	// 任务统计
	TaskNum        int `json:"task_num"`         // 任务总数
	TaskComplete   int `json:"task_complete"`    // 已完成任务数
	TaskPercent    int `json:"task_percent"`     // 任务完成百分比
	TaskMyNum      int `json:"task_my_num"`      // 我的任务数
	TaskMyComplete int `json:"task_my_complete"` // 我的完成任务数
	TaskMyPercent  int `json:"task_my_percent"`  // 我的任务完成百分比
}

// GetProjectListRequest 获取项目列表请求
type GetProjectListRequest struct {
	Type          string `json:"type"`          // 可选：项目类型，all、team、personal
	Archived      string `json:"archived"`      // 可选：归档状态，all、yes、no
	GetColumn     string `json:"getcolumn"`     // 可选：同时取列表，yes、no
	GetUserID     string `json:"getuserid"`     // 可选：同时取成员ID，yes、no
	GetStatistics string `json:"getstatistics"` // 可选：同时取任务统计，yes、no
	TimeRange     string `json:"timerange"`     // 可选：时间范围
	Page          int    `json:"page"`          // 可选：当前页，默认1
	PageSize      int    `json:"pagesize"`      // 可选：每页数量，默认50
}

// GetProjectRequest 获取项目信息请求
type GetProjectRequest struct {
	ProjectID int `json:"project_id"` // 必填：项目ID
}

// CreateProjectRequest 创建项目请求
type CreateProjectRequest struct {
	Name     string `json:"name"`     // 必填：项目名称
	Desc     string `json:"desc"`     // 可选：项目描述
	Columns  string `json:"columns"`  // 可选：列表，格式：列表名称1,列表名称2
	Flow     string `json:"flow"`     // 可选：开启流程，open、close
	Personal int    `json:"personal"` // 可选：是否个人项目
}

// UpdateProjectRequest 更新项目请求
type UpdateProjectRequest struct {
	ProjectID     int    `json:"project_id"`     // 必填：项目ID
	Name          string `json:"name"`           // 必填：项目名称
	Desc          string `json:"desc"`           // 可选：项目描述
	ArchiveMethod string `json:"archive_method"` // 可选：归档方式
	ArchiveDays   int    `json:"archive_days"`   // 可选：自动归档天数
}

// ProjectActionRequest 项目操作请求
type ProjectActionRequest struct {
	ProjectID int    `json:"project_id"` // 必填：项目ID
	Type      string `json:"type"`       // 可选：操作类型，如 add、recovery
}

// ------------------------------------------------------------------------------------------
// 任务列表相关结构体
// ------------------------------------------------------------------------------------------

// ProjectColumn 项目列表
type ProjectColumn struct {
	ID        int    `json:"id"`         // 列表ID
	ProjectID int    `json:"project_id"` // 项目ID
	Name      string `json:"name"`       // 列表名称
	Color     string `json:"color"`      // 颜色
	Sort      int    `json:"sort"`       // 排序
	CreatedAt string `json:"created_at"` // 创建时间
	UpdatedAt string `json:"updated_at"` // 更新时间
}

// GetColumnListRequest 获取列表请求
type GetColumnListRequest struct {
	ProjectID int `json:"project_id"` // 必填：项目ID
	Page      int `json:"page"`       // 可选：当前页，默认1
	PageSize  int `json:"pagesize"`   // 可选：每页数量，默认100
}

// CreateColumnRequest 创建列表请求
type CreateColumnRequest struct {
	ProjectID int    `json:"project_id"` // 必填：项目ID
	Name      string `json:"name"`       // 必填：列表名称
}

// UpdateColumnRequest 更新列表请求
type UpdateColumnRequest struct {
	ColumnID int    `json:"column_id"` // 必填：列表ID
	Name     string `json:"name"`      // 可选：列表名称
	Color    string `json:"color"`     // 可选：颜色
}

// ColumnActionRequest 列表操作请求
type ColumnActionRequest struct {
	ColumnID int `json:"column_id"` // 必填：列表ID
}

// ------------------------------------------------------------------------------------------
// 任务相关结构体
// ------------------------------------------------------------------------------------------

// ProjectTask 项目任务
type ProjectTask struct {
	ID           int    `json:"id"`             // 任务ID
	ProjectID    int    `json:"project_id"`     // 项目ID
	ColumnID     int    `json:"column_id"`      // 列表ID
	ParentID     int    `json:"parent_id"`      // 父任务ID
	Name         string `json:"name"`           // 任务名称
	Desc         string `json:"desc"`           // 任务描述
	StartAt      string `json:"start_at"`       // 开始时间
	EndAt        string `json:"end_at"`         // 结束时间
	CompleteAt   string `json:"complete_at"`    // 完成时间
	ArchivedAt   string `json:"archived_at"`    // 归档时间
	CreatedAt    string `json:"created_at"`     // 创建时间
	UpdatedAt    string `json:"updated_at"`     // 更新时间
	UserID       int    `json:"userid"`         // 创建者ID
	DialogID     int    `json:"dialog_id"`      // 对话ID
	FlowItemID   int    `json:"flow_item_id"`   // 流程状态ID
	FlowItemName string `json:"flow_item_name"` // 流程状态名称
	Visibility   int    `json:"visibility"`     // 可见性
	Color        string `json:"color"`          // 颜色
	// 统计信息
	FileNum     int `json:"file_num"`     // 文件数量
	MsgNum      int `json:"msg_num"`      // 消息数量
	SubNum      int `json:"sub_num"`      // 子任务数量
	SubComplete int `json:"sub_complete"` // 子任务完成数量
	Percent     int `json:"percent"`      // 完成百分比
	// 关联数据
	ProjectName        string             `json:"project_name"`                   // 项目名称
	ColumnName         string             `json:"column_name"`                    // 列表名称
	TaskTag            []TaskTag          `json:"task_tag"`                       // 任务标签
	CustomFields       map[string]any     `json:"custom_fields,omitempty"`        // 自定义字段原始值（field_id -> value）
	CustomFieldsDetail []TaskFieldDisplay `json:"custom_fields_detail,omitempty"` // 自定义字段可读摘要（doo task view 自动填充）
}

// TaskFieldDisplay 任务自定义字段可读项（便于直接阅读字段名与显示值）
type TaskFieldDisplay struct {
	FieldID int    `json:"field_id"`        // 字段ID
	Name    string `json:"name"`            // 字段名称
	Type    string `json:"type"`            // 字段类型
	Scope   string `json:"scope,omitempty"` // 作用域 global|project
	Value   any    `json:"value"`           // 原始值
	Display string `json:"display"`         // 人类可读展示值
}

// TaskTag 任务标签（ProjectTaskTag）
type TaskTag struct {
	ID        int    `json:"id"`         // 标签ID
	ProjectID int    `json:"project_id"` // 项目ID
	TaskID    int    `json:"task_id"`    // 任务ID
	Name      string `json:"name"`       // 名称
	Color     string `json:"color"`      // 颜色
}

// TaskFile 任务文件
type TaskFile struct {
	ID        int    `json:"id"`         // 文件ID
	TaskID    int    `json:"task_id"`    // 任务ID
	Name      string `json:"name"`       // 文件名
	Ext       string `json:"ext"`        // 文件扩展名
	Size      int    `json:"size"`       // 文件大小
	Path      string `json:"path"`       // 文件路径
	Thumb     string `json:"thumb"`      // 缩略图
	UserID    int    `json:"userid"`     // 上传者ID
	CreatedAt string `json:"created_at"` // 创建时间
	UpdatedAt string `json:"updated_at"` // 更新时间
}

// TaskContent 任务内容
type TaskContent struct {
	Content string `json:"content"` // 任务内容
	Type    string `json:"type"`    // 内容类型
}

// GetTaskListRequest 获取任务列表请求
type GetTaskListRequest struct {
	ProjectID int    `json:"project_id"` // 可选：项目ID
	ParentID  int    `json:"parent_id"`  // 可选：主任务ID
	Archived  string `json:"archived"`   // 可选：归档状态，all、yes、no
	Deleted   string `json:"deleted"`    // 可选：删除状态，all、yes、no
	TimeRange string `json:"timerange"`  // 可选：时间范围
	Page      int    `json:"page"`       // 可选：当前页，默认1
	PageSize  int    `json:"pagesize"`   // 可选：每页数量，默认100
}

// GetTaskRequest 获取任务信息请求
type GetTaskRequest struct {
	TaskID   int    `json:"task_id"`  // 必填：任务ID
	Archived string `json:"archived"` // 可选：归档状态，all、yes、no
}

// GetTaskContentRequest 获取任务内容请求
type GetTaskContentRequest struct {
	TaskID    int `json:"task_id"`    // 必填：任务ID
	HistoryID int `json:"history_id"` // 可选：历史ID
}

// GetTaskFilesRequest 获取任务文件请求
type GetTaskFilesRequest struct {
	TaskID int `json:"task_id"` // 必填：任务ID
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	ProjectID int      `json:"project_id"` // 必填：项目ID
	ColumnID  any      `json:"column_id"`  // 可选：列表ID
	Name      string   `json:"name"`       // 必填：任务名称
	Content   string   `json:"content"`    // 可选：任务内容
	Times     []string `json:"times"`      // 可选：计划时间
	Owner        []int          `json:"owner"`                   // 可选：负责人
	Top          int            `json:"top"`                     // 可选：置顶
	CustomFields map[string]any `json:"custom_fields,omitempty"` // 可选：自定义字段（键支持字段ID或名称，选项支持ID或名称）
}

// CreateSubTaskRequest 创建子任务请求
type CreateSubTaskRequest struct {
	TaskID int    `json:"task_id"` // 必填：任务ID
	Name   string `json:"name"`    // 必填：任务名称
}

// UpdateTaskRequest 更新任务请求
type UpdateTaskRequest struct {
	TaskID     int      `json:"task_id"`     // 必填：任务ID
	Name       string   `json:"name"`        // 可选：任务名称
	Content    string   `json:"content"`     // 可选：任务内容
	Times      []string `json:"times"`       // 可选：计划时间
	Owner      []int    `json:"owner"`       // 可选：负责人
	Assist     []int    `json:"assist"`      // 可选：协助人
	Color      string   `json:"color"`       // 可选：颜色
	Visibility int      `json:"visibility"`  // 可选：可见性
	CompleteAt any      `json:"complete_at"` // 可选：完成时间
}

// TaskActionRequest 任务操作请求
type TaskActionRequest struct {
	TaskID int    `json:"task_id"` // 必填：任务ID
	Type   string `json:"type"`    // 可选：操作类型，如 add、recovery、delete
}

// CreateTaskDialogRequest 创建任务对话请求
type CreateTaskDialogRequest struct {
	TaskID int `json:"task_id"` // 必填：任务ID
}

// CreateTaskDialogResponse 创建任务对话响应
type CreateTaskDialogResponse struct {
	ID         int `json:"id"`          // 任务ID
	DialogID   int `json:"dialog_id"`   // 对话ID
	DialogData any `json:"dialog_data"` // 对话数据
}

// ------------------------------------------------------------------------------------------
// 系统相关结构体
// ------------------------------------------------------------------------------------------

// SystemSettings 系统设置
type SystemSettings struct {
	// 用户注册设置
	Reg *string `json:"reg"` // 用户注册开关：open/close

	// 任务设置
	TaskDefaultTime *[]string `json:"task_default_time"` // 任务默认时间

	// 系统信息
	SystemAlias   *string `json:"system_alias"`   // 系统别名
	SystemWelcome string  `json:"system_welcome"` // 系统欢迎语

	// 服务器信息
	ServerTimezone *string `json:"server_timezone"` // 服务器时区
	ServerVersion  *string `json:"server_version"`  // 服务器版本
}

// VersionInfo 版本信息
type VersionInfo struct {
	DeviceCount int    `json:"device_count"` // 设备数量
	Version     string `json:"version"`      // 版本号
}

// ------------------------------------------------------------------------------------------
// 应用角标相关结构体
// ------------------------------------------------------------------------------------------

// AppBadgeOptions 设置应用菜单角标可选参数
type AppBadgeOptions struct {
	Count   int    // 可选：角标数字，默认 0
	Dot     bool   // 可选：是否显示小红点，默认 false
	MenuKey string // 可选：菜单标识，留空表示应用第一个菜单
}

// SetAppBadgeRequest 设置应用菜单角标请求
type SetAppBadgeRequest struct {
	AppID   string `json:"appid"`              // 必填：应用 appid
	Secret  string `json:"secret"`             // 必填：应用独立密钥
	UserID  any    `json:"userid"`             // 必填：用户ID，支持单个 int 或 []int
	MenuKey string `json:"menu_key,omitempty"` // 可选：菜单标识，留空表示应用第一个菜单
	Count   int    `json:"count"`              // 可选：角标数字，默认 0
	Dot     bool   `json:"dot"`                // 可选：是否显示小红点，默认 false
}

// ------------------------------------------------------------------------------------------
// 错误类型（调用方可用 errors.As 区分；Error() 文本与旧版一致）
// ------------------------------------------------------------------------------------------

// APIError 主程序返回 ret != 1 的业务错误。
type APIError struct {
	Ret  int
	Msg  string
	Data json.RawMessage
}

func (e *APIError) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	return fmt.Sprintf("API error: %d", e.Ret)
}

// HTTPError 主程序返回非 200 状态码。
type HTTPError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s, body: %s", e.StatusCode, e.Status, e.Body)
}

// TransportError 请求未到达或未完成（网络不可达、超时等）。
type TransportError struct {
	Err error
}

func (e *TransportError) Error() string { return "request failed: " + e.Err.Error() }
func (e *TransportError) Unwrap() error { return e.Err }

// Timeout 是否为超时。
func (e *TransportError) Timeout() bool {
	var t interface{ Timeout() bool }
	return errors.As(e.Err, &t) && t.Timeout()
}
