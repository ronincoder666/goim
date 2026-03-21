package xerror

// SocialError 社交错误码
const SocialError = 3101000

var (
	InvalidUserIdErr      = NewCodeError(SocialError+1, "申请者id为空")
	InvalidFriendIDErr    = NewCodeError(SocialError+2, "接收者id为空")
	CannotAddSelfErr      = NewCodeError(SocialError+3, "不能添加自己为好友哦")
	ApplyRemarkTooLongErr = NewCodeError(SocialError+4, "申请备注太长了")
	PendingApplyExistsErr = NewCodeError(SocialError+5, "已经申请过了")
	AlreadyFriendsErr     = NewCodeError(SocialError+6, "已经是好友了")
	InvalidApplyIDErr     = NewCodeError(SocialError+7, "非法的申请id")
	InvalidStatusErr      = NewCodeError(SocialError+8, "非法的确认好友状态id")
	FriendDeletedErr      = NewCodeError(SocialError+9, "已经删除好友关系了")
	InvalidGroupNameErr   = NewCodeError(SocialError+10, "群名称为空")
	InvalidOwnerIdErr     = NewCodeError(SocialError+11, "群主ID为空")
	InvalidGroupIdErr     = NewCodeError(SocialError+12, "群ID为空")
	InvalidOldOwnerIdErr  = NewCodeError(SocialError+13, "原群主ID为空")
	InvalidNewOwnerIdErr  = NewCodeError(SocialError+14, "新群主ID为空")
	InvalidGroupUserIdErr = NewCodeError(SocialError+15, "群成员ID为空")
	InvalidOperatorIdErr  = NewCodeError(SocialError+16, "操作者ID为空")
)
