// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRulesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListRulesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListRulesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListRulesResponseBody
	GetRequestId() *string
	SetRules(v []*ListRulesResponseBodyRules) *ListRulesResponseBody
	GetRules() []*ListRulesResponseBodyRules
	SetTotalCount(v int32) *ListRulesResponseBody
	GetTotalCount() *int32
}

type ListRulesResponseBody struct {
	// The maximum number of records returned for this request.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// Indicates whether a next query exists. Valid values:
	//
	// - If **NextToken*	- is empty, no next query exists.
	//
	// - If **NextToken*	- is returned, the value indicates the token for the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CEF72CEB-54B6-4AE8-B225-F876F******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of forwarding rules.
	Rules []*ListRulesResponseBodyRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	// The total number of data records returned for the current request.
	//
	// example:
	//
	// 1000
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListRulesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBody) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListRulesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListRulesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListRulesResponseBody) GetRules() []*ListRulesResponseBodyRules {
	return s.Rules
}

func (s *ListRulesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListRulesResponseBody) SetMaxResults(v int32) *ListRulesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListRulesResponseBody) SetNextToken(v string) *ListRulesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListRulesResponseBody) SetRequestId(v string) *ListRulesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListRulesResponseBody) SetRules(v []*ListRulesResponseBodyRules) *ListRulesResponseBody {
	s.Rules = v
	return s
}

func (s *ListRulesResponseBody) SetTotalCount(v int32) *ListRulesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListRulesResponseBody) Validate() error {
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRules struct {
	// The direction of the forwarding rule. Valid values:
	//
	// 	- Request (default): request-based. Condition matching and corresponding processing are performed on requests sent from clients to ALB.
	//
	// 	- Response: response-based. Condition matching and corresponding processing are performed on responses returned from backend server groups to ALB.
	//
	// > ALB Basic Edition instances do not support the Response type.
	//
	// example:
	//
	// Request
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The ID of the listener to which the forwarding rule belongs.
	//
	// example:
	//
	// lsn-i35udpz3pxsmnf****
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The instance ID of the load balancing instance to which the forwarding rule belongs.
	//
	// example:
	//
	// alb-x30o38azsuj0sx****
	LoadBalancerId *string `json:"LoadBalancerId,omitempty" xml:"LoadBalancerId,omitempty"`
	// The rule priority. Valid values: **1*	- to **10000**. A smaller value indicates a higher priority.
	//
	// > Rule priorities must be unique within the same listener.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The list of forwarding rule actions.
	RuleActions []*ListRulesResponseBodyRulesRuleActions `json:"RuleActions,omitempty" xml:"RuleActions,omitempty" type:"Repeated"`
	// The list of forwarding rule conditions.
	RuleConditions []*ListRulesResponseBodyRulesRuleConditions `json:"RuleConditions,omitempty" xml:"RuleConditions,omitempty" type:"Repeated"`
	// The forwarding rule ID.
	//
	// example:
	//
	// rule-bpn0kn908w4nbw****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The name of the forwarding rule. The name must be 2 to 128 characters in length and can contain letters, digits, periods (.), underscores (_), and hyphens (-). The name must start with a letter.
	//
	// example:
	//
	// rule-instance-test
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The status of the forwarding rule. Valid values:
	//
	// - **Provisioning**: being created.
	//
	// - **Configuring**: being modified.
	//
	// - **Available**: running.
	//
	// example:
	//
	// Available
	RuleStatus *string `json:"RuleStatus,omitempty" xml:"RuleStatus,omitempty"`
	// The tags.
	Tags []*ListRulesResponseBodyRulesTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRules) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRules) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRules) GetDirection() *string {
	return s.Direction
}

func (s *ListRulesResponseBodyRules) GetListenerId() *string {
	return s.ListenerId
}

func (s *ListRulesResponseBodyRules) GetLoadBalancerId() *string {
	return s.LoadBalancerId
}

func (s *ListRulesResponseBodyRules) GetPriority() *int32 {
	return s.Priority
}

func (s *ListRulesResponseBodyRules) GetRuleActions() []*ListRulesResponseBodyRulesRuleActions {
	return s.RuleActions
}

func (s *ListRulesResponseBodyRules) GetRuleConditions() []*ListRulesResponseBodyRulesRuleConditions {
	return s.RuleConditions
}

func (s *ListRulesResponseBodyRules) GetRuleId() *string {
	return s.RuleId
}

func (s *ListRulesResponseBodyRules) GetRuleName() *string {
	return s.RuleName
}

func (s *ListRulesResponseBodyRules) GetRuleStatus() *string {
	return s.RuleStatus
}

func (s *ListRulesResponseBodyRules) GetTags() []*ListRulesResponseBodyRulesTags {
	return s.Tags
}

func (s *ListRulesResponseBodyRules) SetDirection(v string) *ListRulesResponseBodyRules {
	s.Direction = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetListenerId(v string) *ListRulesResponseBodyRules {
	s.ListenerId = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetLoadBalancerId(v string) *ListRulesResponseBodyRules {
	s.LoadBalancerId = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetPriority(v int32) *ListRulesResponseBodyRules {
	s.Priority = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetRuleActions(v []*ListRulesResponseBodyRulesRuleActions) *ListRulesResponseBodyRules {
	s.RuleActions = v
	return s
}

func (s *ListRulesResponseBodyRules) SetRuleConditions(v []*ListRulesResponseBodyRulesRuleConditions) *ListRulesResponseBodyRules {
	s.RuleConditions = v
	return s
}

func (s *ListRulesResponseBodyRules) SetRuleId(v string) *ListRulesResponseBodyRules {
	s.RuleId = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetRuleName(v string) *ListRulesResponseBodyRules {
	s.RuleName = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetRuleStatus(v string) *ListRulesResponseBodyRules {
	s.RuleStatus = &v
	return s
}

func (s *ListRulesResponseBodyRules) SetTags(v []*ListRulesResponseBodyRulesTags) *ListRulesResponseBodyRules {
	s.Tags = v
	return s
}

func (s *ListRulesResponseBodyRules) Validate() error {
	if s.RuleActions != nil {
		for _, item := range s.RuleActions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RuleConditions != nil {
		for _, item := range s.RuleConditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleActions struct {
	// The CORS configuration.
	CorsConfig *ListRulesResponseBodyRulesRuleActionsCorsConfig `json:"CorsConfig,omitempty" xml:"CorsConfig,omitempty" type:"Struct"`
	// The fixed response configuration.
	FixedResponseConfig *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig `json:"FixedResponseConfig,omitempty" xml:"FixedResponseConfig,omitempty" type:"Struct"`
	// The forward group configuration.
	ForwardGroupConfig *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig `json:"ForwardGroupConfig,omitempty" xml:"ForwardGroupConfig,omitempty" type:"Struct"`
	// The insert header field configuration.
	InsertHeaderConfig *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig `json:"InsertHeaderConfig,omitempty" xml:"InsertHeaderConfig,omitempty" type:"Struct"`
	// The order in which the forwarding rule action is executed. Valid values: **1*	- to **50000**. Actions are executed in ascending order of value. The value cannot be empty or duplicated.
	//
	// example:
	//
	// 1
	Order *int32 `json:"Order,omitempty" xml:"Order,omitempty"`
	// The redirect configuration.
	RedirectConfig *ListRulesResponseBodyRulesRuleActionsRedirectConfig `json:"RedirectConfig,omitempty" xml:"RedirectConfig,omitempty" type:"Struct"`
	// The remove HTTP header configuration.
	RemoveHeaderConfig *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig `json:"RemoveHeaderConfig,omitempty" xml:"RemoveHeaderConfig,omitempty" type:"Struct"`
	// The rewrite configuration.
	RewriteConfig *ListRulesResponseBodyRulesRuleActionsRewriteConfig `json:"RewriteConfig,omitempty" xml:"RewriteConfig,omitempty" type:"Struct"`
	// The traffic throttling configuration.
	TrafficLimitConfig *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig `json:"TrafficLimitConfig,omitempty" xml:"TrafficLimitConfig,omitempty" type:"Struct"`
	// The traffic mirror configuration.
	TrafficMirrorConfig *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig `json:"TrafficMirrorConfig,omitempty" xml:"TrafficMirrorConfig,omitempty" type:"Struct"`
	// The action type. Valid values:
	//
	// - **ForwardGroup**: forwards requests to multiple virtual server groups.
	//
	// - **Redirect**: redirects requests.
	//
	// - **FixedResponse**: returns a fixed response.
	//
	// - **Rewrite**: rewrites requests.
	//
	// - **InsertHeader**: inserts a header field.
	//
	// - **RemoveHeaderConfig**: deletes a header field.
	//
	// - **TrafficLimitConfig**: throttles traffic.
	//
	// - **TrafficMirrorConfig**: mirrors traffic.
	//
	// - **CorsConfig**: enables cross-origin resource sharing (CORS).
	//
	// example:
	//
	// ForwardGroup
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActions) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActions) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActions) GetCorsConfig() *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	return s.CorsConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetFixedResponseConfig() *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig {
	return s.FixedResponseConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetForwardGroupConfig() *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig {
	return s.ForwardGroupConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetInsertHeaderConfig() *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig {
	return s.InsertHeaderConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetOrder() *int32 {
	return s.Order
}

func (s *ListRulesResponseBodyRulesRuleActions) GetRedirectConfig() *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	return s.RedirectConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetRemoveHeaderConfig() *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig {
	return s.RemoveHeaderConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetRewriteConfig() *ListRulesResponseBodyRulesRuleActionsRewriteConfig {
	return s.RewriteConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetTrafficLimitConfig() *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig {
	return s.TrafficLimitConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetTrafficMirrorConfig() *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig {
	return s.TrafficMirrorConfig
}

func (s *ListRulesResponseBodyRulesRuleActions) GetType() *string {
	return s.Type
}

func (s *ListRulesResponseBodyRulesRuleActions) SetCorsConfig(v *ListRulesResponseBodyRulesRuleActionsCorsConfig) *ListRulesResponseBodyRulesRuleActions {
	s.CorsConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetFixedResponseConfig(v *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) *ListRulesResponseBodyRulesRuleActions {
	s.FixedResponseConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetForwardGroupConfig(v *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) *ListRulesResponseBodyRulesRuleActions {
	s.ForwardGroupConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetInsertHeaderConfig(v *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) *ListRulesResponseBodyRulesRuleActions {
	s.InsertHeaderConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetOrder(v int32) *ListRulesResponseBodyRulesRuleActions {
	s.Order = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetRedirectConfig(v *ListRulesResponseBodyRulesRuleActionsRedirectConfig) *ListRulesResponseBodyRulesRuleActions {
	s.RedirectConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetRemoveHeaderConfig(v *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) *ListRulesResponseBodyRulesRuleActions {
	s.RemoveHeaderConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetRewriteConfig(v *ListRulesResponseBodyRulesRuleActionsRewriteConfig) *ListRulesResponseBodyRulesRuleActions {
	s.RewriteConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetTrafficLimitConfig(v *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) *ListRulesResponseBodyRulesRuleActions {
	s.TrafficLimitConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetTrafficMirrorConfig(v *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) *ListRulesResponseBodyRulesRuleActions {
	s.TrafficMirrorConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) SetType(v string) *ListRulesResponseBodyRulesRuleActions {
	s.Type = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActions) Validate() error {
	if s.CorsConfig != nil {
		if err := s.CorsConfig.Validate(); err != nil {
			return err
		}
	}
	if s.FixedResponseConfig != nil {
		if err := s.FixedResponseConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ForwardGroupConfig != nil {
		if err := s.ForwardGroupConfig.Validate(); err != nil {
			return err
		}
	}
	if s.InsertHeaderConfig != nil {
		if err := s.InsertHeaderConfig.Validate(); err != nil {
			return err
		}
	}
	if s.RedirectConfig != nil {
		if err := s.RedirectConfig.Validate(); err != nil {
			return err
		}
	}
	if s.RemoveHeaderConfig != nil {
		if err := s.RemoveHeaderConfig.Validate(); err != nil {
			return err
		}
	}
	if s.RewriteConfig != nil {
		if err := s.RewriteConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TrafficLimitConfig != nil {
		if err := s.TrafficLimitConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TrafficMirrorConfig != nil {
		if err := s.TrafficMirrorConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleActionsCorsConfig struct {
	// Specifies whether credentials are allowed. Valid values:
	//
	// - **on**: Credentials are allowed.
	//
	// - **off**: Credentials are not allowed.
	//
	// example:
	//
	// on
	AllowCredentials *string `json:"AllowCredentials,omitempty" xml:"AllowCredentials,omitempty"`
	// The allowed cross-origin headers.
	AllowHeaders []*string `json:"AllowHeaders,omitempty" xml:"AllowHeaders,omitempty" type:"Repeated"`
	// The HTTP methods allowed for cross-origin access.
	AllowMethods []*string `json:"AllowMethods,omitempty" xml:"AllowMethods,omitempty" type:"Repeated"`
	// The allowed origins.
	AllowOrigin []*string `json:"AllowOrigin,omitempty" xml:"AllowOrigin,omitempty" type:"Repeated"`
	// The headers that can be exposed.
	ExposeHeaders []*string `json:"ExposeHeaders,omitempty" xml:"ExposeHeaders,omitempty" type:"Repeated"`
	// The maximum cache time for preflight requests in the browser. Unit: seconds.
	//
	// Valid values: **-1*	- to **172800**.
	//
	// example:
	//
	// 1000
	MaxAge *int64 `json:"MaxAge,omitempty" xml:"MaxAge,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsCorsConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsCorsConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetAllowCredentials() *string {
	return s.AllowCredentials
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetAllowHeaders() []*string {
	return s.AllowHeaders
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetAllowMethods() []*string {
	return s.AllowMethods
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetAllowOrigin() []*string {
	return s.AllowOrigin
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetExposeHeaders() []*string {
	return s.ExposeHeaders
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) GetMaxAge() *int64 {
	return s.MaxAge
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetAllowCredentials(v string) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.AllowCredentials = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetAllowHeaders(v []*string) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.AllowHeaders = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetAllowMethods(v []*string) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.AllowMethods = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetAllowOrigin(v []*string) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.AllowOrigin = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetExposeHeaders(v []*string) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.ExposeHeaders = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) SetMaxAge(v int64) *ListRulesResponseBodyRulesRuleActionsCorsConfig {
	s.MaxAge = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsCorsConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsFixedResponseConfig struct {
	// The fixed content to return. The content can be up to 1 KB in size and can contain only ASCII characters.
	//
	// example:
	//
	// dssacav
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The format of the fixed content to return.
	//
	// Valid values: **text/plain**, **text/css**, **text/html**, **application/javascript**, and **application/json**.
	//
	// example:
	//
	// text/plain
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The HTTP response code to return. Only numeric strings in the format of **HTTP_2xx**, **HTTP_4xx**, and **HTTP_5xx*	- are supported, where **x*	- is any digit.
	//
	// example:
	//
	// HTTP_2xx
	HttpCode *string `json:"HttpCode,omitempty" xml:"HttpCode,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) GetContent() *string {
	return s.Content
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) GetContentType() *string {
	return s.ContentType
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) SetContent(v string) *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig {
	s.Content = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) SetContentType(v string) *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig {
	s.ContentType = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) SetHttpCode(v string) *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig {
	s.HttpCode = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsFixedResponseConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsForwardGroupConfig struct {
	// The session persistence configuration across server groups.
	ServerGroupStickySession *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession `json:"ServerGroupStickySession,omitempty" xml:"ServerGroupStickySession,omitempty" type:"Struct"`
	// The list of destination server groups to which requests are forwarded.
	ServerGroupTuples []*ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) GetServerGroupStickySession() *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	return s.ServerGroupStickySession
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) GetServerGroupTuples() []*ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) SetServerGroupStickySession(v *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig {
	s.ServerGroupStickySession = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) SetServerGroupTuples(v []*ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfig) Validate() error {
	if s.ServerGroupStickySession != nil {
		if err := s.ServerGroupStickySession.Validate(); err != nil {
			return err
		}
	}
	if s.ServerGroupTuples != nil {
		for _, item := range s.ServerGroupTuples {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession struct {
	// Specifies whether to enable session persistence across server groups when multiple server groups are specified.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The timeout period for session persistence when Enabled is set to true. Unit: seconds. Valid values: 1 to 86400.
	//
	// example:
	//
	// 100
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) GetTimeout() *int32 {
	return s.Timeout
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) SetEnabled(v bool) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Enabled = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) SetTimeout(v int32) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Timeout = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupStickySession) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples struct {
	// The ID of the destination server group to which requests are forwarded.
	//
	// example:
	//
	// sgp-atstuj3rtoptyui****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The weight. Valid values: **0*	- to **100**.
	//
	// example:
	//
	// 2
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) GetWeight() *int32 {
	return s.Weight
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) SetServerGroupId(v string) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) SetWeight(v int32) *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples {
	s.Weight = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsForwardGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig struct {
	// The name of the header field to insert. The name must be 1 to 40 characters in length and can contain lowercase and uppercase letters a to z, digits, underscores (_), and hyphens (-). The header field name cannot be used more than once in `InsertHeader`.
	//
	// > You cannot use **Cookie*	- or **Host*	- as the header field name.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The content of the header field to insert.
	//
	// - If **ValueType*	- is set to **SystemDefined**, the following values are supported:
	//
	//     - **ClientSrcPort**: the client port.
	//
	//     - **ClientSrcIp**: the client IP address.
	//
	//     - **Protocol**: the protocol used by the client request (HTTP or HTTPS).
	//
	//     - **SLBId**: the load balancing instance ID.
	//
	//     - **SLBPort**: the load balancing instance listener port.
	//
	// - If **ValueType*	- is set to **UserDefined**: you can specify a custom header field content. The content must be 1 to 128 characters in length and can contain wildcards such as asterisks (\*) and question marks (?), as well as printable characters with ASCII values in the range of `ch >= 32 && ch < 127`. The content cannot start or end with a space.
	//
	// - If **ValueType*	- is set to **ReferenceHeader**: you can reference a field from the request header. The value must be 1 to 128 characters in length and can contain lowercase letters a to z, digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// ClientSrcPort
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The content type of the header field. Valid values:
	//
	// - **UserDefined**: user-defined.
	//
	// - **ReferenceHeader**: references a field from the client request header.
	//
	// - **SystemDefined**: system-defined.
	//
	// example:
	//
	// SystemDefined
	ValueType *string `json:"ValueType,omitempty" xml:"ValueType,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) GetValue() *string {
	return s.Value
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) GetValueType() *string {
	return s.ValueType
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) SetKey(v string) *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) SetValue(v string) *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig {
	s.Value = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) SetValueType(v string) *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig {
	s.ValueType = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsInsertHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsRedirectConfig struct {
	// The host address to redirect to. Valid values:
	//
	// - **${host}*	- (default): this value cannot be concatenated with other characters.
	//
	// - Other values. The character set and format restrictions are as follows:
	//
	//     - The hostname must be 3 to 128 characters in length and can contain lowercase letters a to z, digits, hyphens (-), periods (.), asterisks (\*), and question marks (?).
	//
	//     - The hostname must contain at least one period (.) and cannot start or end with a period (.).
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-).
	//
	//     - Hyphens (-) cannot appear at the beginning or end of other domain labels.
	//
	//     - Asterisks (\*) and question marks (?) can appear at any position within a domain label.
	//
	// example:
	//
	// www.example.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The redirect type. Valid values: **301**, **302**, **303**, **307**, and **308**.
	//
	// example:
	//
	// 301
	HttpCode *string `json:"HttpCode,omitempty" xml:"HttpCode,omitempty"`
	// The path to redirect to. Valid values:
	//
	// - **${path}*	- (default): you can reference **${host}**, **${protocol}**, and **${port}**, which consist of **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. These variables can be used together or concatenated with strings from the following valid character set.
	//
	// - Other values. The character set and format restrictions are as follows:
	//
	//     - The path must be 1 to 128 characters in length.
	//
	//     - The path must start with a forward slash (/) and can contain letters, digits, and the special characters `$-_.+/&~@:`. The characters `"%#;!()[]^," ` are not supported. Asterisks (\*) and question marks (?) are supported as wildcards.
	//
	// example:
	//
	// /test
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The port to redirect to. Valid values:
	//
	// - **${port}*	- (default): this value cannot be used with other characters.
	//
	// - Other values: **1*	- to **63335**.
	//
	// example:
	//
	// 10
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The protocol to redirect to. Valid values:
	//
	// - **${protocol}*	- (default): this value cannot be concatenated with other characters.
	//
	// - **HTTP*	- or **HTTPS**.
	//
	//
	//
	// > HTTPS listeners support only redirects to HTTPS.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The query string to redirect to. The query string must be 1 to 128 characters in length and can contain lowercase letters and visible characters. The characters `#[]{}\|<>&` are not supported.
	//
	// example:
	//
	// quert
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsRedirectConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsRedirectConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetHost() *string {
	return s.Host
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetPath() *string {
	return s.Path
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetPort() *string {
	return s.Port
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) GetQuery() *string {
	return s.Query
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetHost(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.Host = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetHttpCode(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.HttpCode = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetPath(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.Path = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetPort(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.Port = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetProtocol(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.Protocol = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) SetQuery(v string) *ListRulesResponseBodyRulesRuleActionsRedirectConfig {
	s.Query = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRedirectConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig struct {
	// The name of the header field to remove. The name must be 1 to 40 characters in length and can contain lowercase and uppercase letters a to z, digits, underscores (_), and hyphens (-). The header field name cannot be used more than once in RemoveHeader.
	//
	// 	- Request direction (Direction is set to Request): the header name cannot be set to the following fields (case-insensitive): `slb-id`, `slb-ip`, `x-forwarded-for`, `x-forwarded-proto`, `x-forwarded-eip`, `x-forwarded-port`, `x-forwarded-client-srcport`, `connection`, `upgrade`, `content-length`, `transfer-encoding`, `keep-alive`, `te`, `host`, `cookie`, `remoteip`, `authority`.
	//
	// 	- Response direction (Direction is set to Response): the header name cannot be set to the following fields (case-insensitive): `connection`, `upgrade`, `content-length`, `transfer-encoding`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) SetKey(v string) *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRemoveHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsRewriteConfig struct {
	// The host address to redirect to. Valid values:
	//
	// - **${host}*	- (default): this value cannot be concatenated with other characters.
	//
	// - Other values. The character set and format restrictions are as follows:
	//
	//     - The hostname must be 3 to 128 characters in length and can contain lowercase letters a to z, digits, hyphens (-), periods (.), asterisks (\*), and question marks (?).
	//
	//     - The hostname must contain at least one period (.) and cannot start or end with a period (.).
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-).
	//
	//     - Hyphens (-) cannot appear at the beginning or end of other domain labels.
	//
	//     - Asterisks (\*) and question marks (?) can appear at any position within a domain label.
	//
	// example:
	//
	// www.example.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The destination path for the internal redirect. The path must be 1 to 128 characters in length, start with a forward slash (/), and can contain letters, digits, asterisks (\*), question marks (?), and `$-_.+/&~@:`. The characters `"%#;!()[]^," ` are not supported.
	//
	// example:
	//
	// /tsdf
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The query string for the internal redirect. The query string must be 1 to 128 characters in length and can contain lowercase letters and visible characters. The characters `#[]{}\|<>&` are not supported.
	//
	// example:
	//
	// quedsa
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsRewriteConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsRewriteConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) GetHost() *string {
	return s.Host
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) GetPath() *string {
	return s.Path
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) GetQuery() *string {
	return s.Query
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) SetHost(v string) *ListRulesResponseBodyRulesRuleActionsRewriteConfig {
	s.Host = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) SetPath(v string) *ListRulesResponseBodyRulesRuleActionsRewriteConfig {
	s.Path = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) SetQuery(v string) *ListRulesResponseBodyRulesRuleActionsRewriteConfig {
	s.Query = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsRewriteConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig struct {
	// The QPS for each IP address. Valid values: **1*	- to **100000**.
	//
	// > If you configure both the **QPS*	- and **PerIpQps*	- parameters, the value of **PerIpQps*	- must be smaller than the value of **QPS**.
	//
	// example:
	//
	// 80
	PerIpQps *int32 `json:"PerIpQps,omitempty" xml:"PerIpQps,omitempty"`
	// The queries per second (QPS). Valid values: **1*	- to **100000**.
	//
	// example:
	//
	// 4
	QPS *int32 `json:"QPS,omitempty" xml:"QPS,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) GetPerIpQps() *int32 {
	return s.PerIpQps
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) GetQPS() *int32 {
	return s.QPS
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) SetPerIpQps(v int32) *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig {
	s.PerIpQps = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) SetQPS(v int32) *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig {
	s.QPS = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficLimitConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig struct {
	// The configuration for mirroring traffic to a server group.
	MirrorGroupConfig *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig `json:"MirrorGroupConfig,omitempty" xml:"MirrorGroupConfig,omitempty" type:"Struct"`
	// The destination of traffic mirroring, which can be a server group.
	//
	// example:
	//
	// ForwardGroupMirror
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) GetMirrorGroupConfig() *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	return s.MirrorGroupConfig
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) GetTargetType() *string {
	return s.TargetType
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) SetMirrorGroupConfig(v *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig {
	s.MirrorGroupConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) SetTargetType(v string) *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig {
	s.TargetType = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfig) Validate() error {
	if s.MirrorGroupConfig != nil {
		if err := s.MirrorGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig struct {
	// The configuration for mirroring traffic to a server group.
	ServerGroupTuples []*ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) GetServerGroupTuples() []*ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) SetServerGroupTuples(v []*ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) Validate() error {
	if s.ServerGroupTuples != nil {
		for _, item := range s.ServerGroupTuples {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples struct {
	// The server group ID.
	//
	// example:
	//
	// sgp-00mkgijak0w4qgz9****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The weight. Valid values: **0*	- to **100**.
	//
	// example:
	//
	// 2
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GetWeight() *int32 {
	return s.Weight
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) SetServerGroupId(v string) *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) SetWeight(v int32) *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	s.Weight = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditions struct {
	// The cookie configuration.
	CookieConfig *ListRulesResponseBodyRulesRuleConditionsCookieConfig `json:"CookieConfig,omitempty" xml:"CookieConfig,omitempty" type:"Struct"`
	// The header field configuration.
	HeaderConfig *ListRulesResponseBodyRulesRuleConditionsHeaderConfig `json:"HeaderConfig,omitempty" xml:"HeaderConfig,omitempty" type:"Struct"`
	// The hostname configuration.
	HostConfig *ListRulesResponseBodyRulesRuleConditionsHostConfig `json:"HostConfig,omitempty" xml:"HostConfig,omitempty" type:"Struct"`
	// The request method configuration.
	MethodConfig *ListRulesResponseBodyRulesRuleConditionsMethodConfig `json:"MethodConfig,omitempty" xml:"MethodConfig,omitempty" type:"Struct"`
	// The forwarding path configuration.
	PathConfig *ListRulesResponseBodyRulesRuleConditionsPathConfig `json:"PathConfig,omitempty" xml:"PathConfig,omitempty" type:"Struct"`
	// The query string configuration.
	QueryStringConfig *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig `json:"QueryStringConfig,omitempty" xml:"QueryStringConfig,omitempty" type:"Struct"`
	// The response HTTP header configuration.
	ResponseHeaderConfig *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig `json:"ResponseHeaderConfig,omitempty" xml:"ResponseHeaderConfig,omitempty" type:"Struct"`
	// The response status code configuration.
	ResponseStatusCodeConfig *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig `json:"ResponseStatusCodeConfig,omitempty" xml:"ResponseStatusCodeConfig,omitempty" type:"Struct"`
	// The source IP-based service traffic matching configuration.
	SourceIpConfig *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig `json:"SourceIpConfig,omitempty" xml:"SourceIpConfig,omitempty" type:"Struct"`
	// The type of the forwarding rule. Valid values:
	//
	// - **Host**: host.
	//
	// - **Path**: path.
	//
	// - **Header**: HTTP header field.
	//
	// - **QueryString**: query character string.
	//
	// - **Method**: request method.
	//
	// - **Cookie**: cookie.
	//
	// - **SourceIp**: source IP address.
	//
	// example:
	//
	// Host
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleConditions) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditions) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetCookieConfig() *ListRulesResponseBodyRulesRuleConditionsCookieConfig {
	return s.CookieConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetHeaderConfig() *ListRulesResponseBodyRulesRuleConditionsHeaderConfig {
	return s.HeaderConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetHostConfig() *ListRulesResponseBodyRulesRuleConditionsHostConfig {
	return s.HostConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetMethodConfig() *ListRulesResponseBodyRulesRuleConditionsMethodConfig {
	return s.MethodConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetPathConfig() *ListRulesResponseBodyRulesRuleConditionsPathConfig {
	return s.PathConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetQueryStringConfig() *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig {
	return s.QueryStringConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetResponseHeaderConfig() *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig {
	return s.ResponseHeaderConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetResponseStatusCodeConfig() *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig {
	return s.ResponseStatusCodeConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetSourceIpConfig() *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig {
	return s.SourceIpConfig
}

func (s *ListRulesResponseBodyRulesRuleConditions) GetType() *string {
	return s.Type
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetCookieConfig(v *ListRulesResponseBodyRulesRuleConditionsCookieConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.CookieConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetHeaderConfig(v *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.HeaderConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetHostConfig(v *ListRulesResponseBodyRulesRuleConditionsHostConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.HostConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetMethodConfig(v *ListRulesResponseBodyRulesRuleConditionsMethodConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.MethodConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetPathConfig(v *ListRulesResponseBodyRulesRuleConditionsPathConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.PathConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetQueryStringConfig(v *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.QueryStringConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetResponseHeaderConfig(v *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.ResponseHeaderConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetResponseStatusCodeConfig(v *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.ResponseStatusCodeConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetSourceIpConfig(v *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) *ListRulesResponseBodyRulesRuleConditions {
	s.SourceIpConfig = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) SetType(v string) *ListRulesResponseBodyRulesRuleConditions {
	s.Type = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditions) Validate() error {
	if s.CookieConfig != nil {
		if err := s.CookieConfig.Validate(); err != nil {
			return err
		}
	}
	if s.HeaderConfig != nil {
		if err := s.HeaderConfig.Validate(); err != nil {
			return err
		}
	}
	if s.HostConfig != nil {
		if err := s.HostConfig.Validate(); err != nil {
			return err
		}
	}
	if s.MethodConfig != nil {
		if err := s.MethodConfig.Validate(); err != nil {
			return err
		}
	}
	if s.PathConfig != nil {
		if err := s.PathConfig.Validate(); err != nil {
			return err
		}
	}
	if s.QueryStringConfig != nil {
		if err := s.QueryStringConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ResponseHeaderConfig != nil {
		if err := s.ResponseHeaderConfig.Validate(); err != nil {
			return err
		}
	}
	if s.ResponseStatusCodeConfig != nil {
		if err := s.ResponseStatusCodeConfig.Validate(); err != nil {
			return err
		}
	}
	if s.SourceIpConfig != nil {
		if err := s.SourceIpConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleConditionsCookieConfig struct {
	// The cookie values.
	Values []*ListRulesResponseBodyRulesRuleConditionsCookieConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsCookieConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsCookieConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfig) GetValues() []*ListRulesResponseBodyRulesRuleConditionsCookieConfigValues {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfig) SetValues(v []*ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) *ListRulesResponseBodyRulesRuleConditionsCookieConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfig) Validate() error {
	if s.Values != nil {
		for _, item := range s.Values {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleConditionsCookieConfigValues struct {
	// The cookie key. The key must be 1 to 100 characters in length and can contain lowercase letters, printable characters, asterisks (*), and question marks (?). The key cannot contain spaces or `#[]{}\|<>&`.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The cookie value. The value must be 1 to 128 characters in length and can contain lowercase letters, printable characters, asterisks (*), and question marks (?). The value cannot contain spaces or `#[]{}\|<>&`.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) GetValue() *string {
	return s.Value
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) SetKey(v string) *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) SetValue(v string) *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues {
	s.Value = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsCookieConfigValues) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsHeaderConfig struct {
	// The header field key. The key must be 1 to 40 characters in length and can contain letters a to z, digits, hyphens (-), and underscores (_). Cookie and Host are not supported.
	//
	// example:
	//
	// Port
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The header field values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsHeaderConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) SetKey(v string) *ListRulesResponseBodyRulesRuleConditionsHeaderConfig {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsHeaderConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsHostConfig struct {
	// The hostnames.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsHostConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsHostConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsHostConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsHostConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsHostConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsHostConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsMethodConfig struct {
	// The request methods.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsMethodConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsMethodConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsMethodConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsMethodConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsMethodConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsMethodConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsPathConfig struct {
	// The forwarding paths.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsPathConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsPathConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsPathConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsPathConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsPathConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsPathConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsQueryStringConfig struct {
	// The query strings.
	Values []*ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) GetValues() []*ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) SetValues(v []*ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfig) Validate() error {
	if s.Values != nil {
		for _, item := range s.Values {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues struct {
	// The query string key. The key must be 1 to 100 characters in length and can contain lowercase letters, printable characters, asterisks (*), and question marks (?). The key cannot contain spaces or `#[]{}\|<>&`.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The query string value. The value must be 1 to 128 characters in length and can contain lowercase letters, printable characters, asterisks (*), and question marks (?). The value cannot contain spaces or `#[]{}\|<>&`.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) GetValue() *string {
	return s.Value
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) SetKey(v string) *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) SetValue(v string) *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues {
	s.Value = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsQueryStringConfigValues) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig struct {
	// The key of the response HTTP header. The key must be 1 to 40 characters in length. It can contain lowercase letters, digits, hyphens (-), and underscores (_). Cookie and Host are not supported.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The list of response HTTP header values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) SetKey(v string) *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig struct {
	// The list of response status codes.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsResponseStatusCodeConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesRuleConditionsSourceIpConfig struct {
	// The source IP addresses to match.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) GetValues() []*string {
	return s.Values
}

func (s *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) SetValues(v []*string) *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig {
	s.Values = v
	return s
}

func (s *ListRulesResponseBodyRulesRuleConditionsSourceIpConfig) Validate() error {
	return dara.Validate(s)
}

type ListRulesResponseBodyRulesTags struct {
	// The tag key. The tag key can be up to 128 characters in length and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. The tag value can be up to 128 characters in length and cannot start with aliyun or acs:. It cannot contain http:// or https://.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s ListRulesResponseBodyRulesTags) String() string {
	return dara.Prettify(s)
}

func (s ListRulesResponseBodyRulesTags) GoString() string {
	return s.String()
}

func (s *ListRulesResponseBodyRulesTags) GetKey() *string {
	return s.Key
}

func (s *ListRulesResponseBodyRulesTags) GetValue() *string {
	return s.Value
}

func (s *ListRulesResponseBodyRulesTags) SetKey(v string) *ListRulesResponseBodyRulesTags {
	s.Key = &v
	return s
}

func (s *ListRulesResponseBodyRulesTags) SetValue(v string) *ListRulesResponseBodyRulesTags {
	s.Value = &v
	return s
}

func (s *ListRulesResponseBodyRulesTags) Validate() error {
	return dara.Validate(s)
}
