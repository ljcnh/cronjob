package consts

const (
	HeaderTenantID = "x-tenant-id"
)

const (
	CtxUserName   = "username"
	CtxTenantUUID = "tenant_uuid"
)

const (
	CreatedBy = "CreatedBy"
	UpdatedBy = "UpdatedBy"
)

const (
	LogIDKey = "log_id"
)

// 运行时变量
const (
	VarTenantUUID = "tenant_uuid"
	VarUserName   = "username"
)

// 运行时机器信息
const (
	PodName = "POD_NAME"
)

// 节点类型
const (
	NodeTypeStartEvent       = "start_event"
	NodeTypeEndEvent         = "end_event"
	NodeTypeExclusiveGatway  = "exclusive_gateway"
	NodeTypeParallelGateway  = "parallel_gateway"
	NodeTypeInclusiveGateway = "inclusive_gateway"
	NodeTypeCallActivity     = "call_activity"
	NodeTypeHttpTask         = "http_task"
	NodeTypeUserTask         = "user_task"
	NodeTypeTimer            = "timer"

	// 暂不使用
	NodeTypeServiceTask       = "service_task"
	NodeTypeTimerEvent        = "timer_event"
	NodeTypeMessageEvent      = "message_event"
	NodeTypeSignalEvent       = "signal_event"
	NodeTypeCompensationEvent = "compensation_event"
	NodeTypeErrorEvent        = "error_event"
	NodeTypeConditionalEvent  = "conditional_event"
	NodeTypeEventSubProcess   = "event_sub_process"
	NodeTypeSubProcess        = "sub_process"
)

var NodeTypes = []string{
	NodeTypeStartEvent,
	NodeTypeEndEvent,
	NodeTypeExclusiveGatway,
	NodeTypeParallelGateway,
	NodeTypeInclusiveGateway,
	NodeTypeCallActivity,
	NodeTypeHttpTask,
	NodeTypeUserTask,
	NodeTypeTimer,
}

// 节点状态
const (
	READY      = "ready"
	RUNNING    = "running"
	FINISHED   = "finished"
	FAILED     = "failed"
	REJECTED   = "rejected"
	REVOKED    = "revoked"
	CLOSED     = "closed"
	TERMINATED = "terminated"
	PENDING    = "pending"
	APPROVED   = "approved"
	DENIED     = "denied"
	SKIPPED    = "skipped"
	UNASSIGNED = "unassigned"
)

var (
	TickerRunningState = []string{
		READY,
		RUNNING,
		FAILED,
		REJECTED,
	}

	TicketFinalState = []string{
		FINISHED,
		REVOKED,
		CLOSED,
		TERMINATED,
	}

	TicketNodeRunningState = []string{
		READY,
		RUNNING,
		PENDING,
		FAILED,
		UNASSIGNED,
	}

	TicketNodeFinalState = []string{
		FINISHED,
		APPROVED,
		DENIED,
		SKIPPED,
		TERMINATED,
	}
)

const (
	ExecutionListenerTicketStart     = "flow:start"
	ExecutionListenerTicketEnd       = "flow:end"
	ExecutionListenerTicketTerminate = "flow:terminate"

	ExecutionListenerTaskStart     = "flow:task:start"
	ExecutionListenerTaskEnd       = "flow:task:end"
	ExecutionListenerTaskTerminate = "flow:task:terminate"
	ExecutionListenerTaskIncident  = "flow:task:incident"
	ExecutionListenerTaskClaim     = "flow:task:claim"
	ExecutionListenerTaskAssignee  = "flow:task:assignee"

	ExecutionListenerSequenceFlowToken = "flow:sequence_flow:token"
)

const (
	JobTypeHTTPTask = "flow.httpTask"
	JobTypeUserTask = "flow.userTask"
)

const (
	JobTypeCallbackTask = "flow.callbackTask"
)

const (
	VarProcessUUID = "process_uuid"
	VarTicketUUID  = "ticket_uuid"
)

const (
	FeelExpressionPrefix = "="
)
