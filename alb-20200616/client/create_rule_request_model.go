// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateRuleRequest
	GetClientToken() *string
	SetDirection(v string) *CreateRuleRequest
	GetDirection() *string
	SetDryRun(v bool) *CreateRuleRequest
	GetDryRun() *bool
	SetListenerId(v string) *CreateRuleRequest
	GetListenerId() *string
	SetPriority(v int32) *CreateRuleRequest
	GetPriority() *int32
	SetRuleActions(v []*CreateRuleRequestRuleActions) *CreateRuleRequest
	GetRuleActions() []*CreateRuleRequestRuleActions
	SetRuleConditions(v []*CreateRuleRequestRuleConditions) *CreateRuleRequest
	GetRuleConditions() []*CreateRuleRequestRuleConditions
	SetRuleName(v string) *CreateRuleRequest
	GetRuleName() *string
	SetTag(v []*CreateRuleRequestTag) *CreateRuleRequest
	GetTag() []*CreateRuleRequestTag
}

type CreateRuleRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must make sure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not set this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is different.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The direction of the forwarding rule. Valid values:
	//
	// - **Request*	- (default): matches and processes packets sent from clients to ALB.
	//
	// - **Response**: matches and processes packets returned from backend server groups to ALB.
	//
	// > ALB instances of Basic Edition do not support the **Response*	- type.
	//
	// example:
	//
	// Request
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs only a dry run and does not create the forwarding rule. The system checks whether the required parameters are set, and validates the request format and service limits. If the request fails the dry run, an error message is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): performs a dry run and sends the request. If the request passes the dry run, an `HTTP 2xx` status code is returned and the operation is performed.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the listener on the Application Load Balancing (ALB) instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-l16uo9y******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The priority of the rule. Valid values: **1*	- to **10000**. A smaller value indicates a higher priority.
	//
	// > The priority of each rule within the same listener must be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The list of forwarding rule actions.
	//
	// This parameter is required.
	RuleActions []*CreateRuleRequestRuleActions `json:"RuleActions,omitempty" xml:"RuleActions,omitempty" type:"Repeated"`
	// The list of forwarding rule conditions.
	//
	// This parameter is required.
	RuleConditions []*CreateRuleRequestRuleConditions `json:"RuleConditions,omitempty" xml:"RuleConditions,omitempty" type:"Repeated"`
	// The forwarding rule name.
	//
	// - Must be 2 to 128 characters in length.
	//
	// - Must start with a letter, Chinese character, or digit. Can contain digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule-doc
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The list of tags.
	Tag []*CreateRuleRequestTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateRuleRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateRuleRequest) GetDirection() *string {
	return s.Direction
}

func (s *CreateRuleRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateRuleRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *CreateRuleRequest) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateRuleRequest) GetRuleActions() []*CreateRuleRequestRuleActions {
	return s.RuleActions
}

func (s *CreateRuleRequest) GetRuleConditions() []*CreateRuleRequestRuleConditions {
	return s.RuleConditions
}

func (s *CreateRuleRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateRuleRequest) GetTag() []*CreateRuleRequestTag {
	return s.Tag
}

func (s *CreateRuleRequest) SetClientToken(v string) *CreateRuleRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateRuleRequest) SetDirection(v string) *CreateRuleRequest {
	s.Direction = &v
	return s
}

func (s *CreateRuleRequest) SetDryRun(v bool) *CreateRuleRequest {
	s.DryRun = &v
	return s
}

func (s *CreateRuleRequest) SetListenerId(v string) *CreateRuleRequest {
	s.ListenerId = &v
	return s
}

func (s *CreateRuleRequest) SetPriority(v int32) *CreateRuleRequest {
	s.Priority = &v
	return s
}

func (s *CreateRuleRequest) SetRuleActions(v []*CreateRuleRequestRuleActions) *CreateRuleRequest {
	s.RuleActions = v
	return s
}

func (s *CreateRuleRequest) SetRuleConditions(v []*CreateRuleRequestRuleConditions) *CreateRuleRequest {
	s.RuleConditions = v
	return s
}

func (s *CreateRuleRequest) SetRuleName(v string) *CreateRuleRequest {
	s.RuleName = &v
	return s
}

func (s *CreateRuleRequest) SetTag(v []*CreateRuleRequestTag) *CreateRuleRequest {
	s.Tag = v
	return s
}

func (s *CreateRuleRequest) Validate() error {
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
	if s.Tag != nil {
		for _, item := range s.Tag {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateRuleRequestRuleActions struct {
	// The CORS configuration.
	CorsConfig *CreateRuleRequestRuleActionsCorsConfig `json:"CorsConfig,omitempty" xml:"CorsConfig,omitempty" type:"Struct"`
	// The fixed response content configuration.
	FixedResponseConfig *CreateRuleRequestRuleActionsFixedResponseConfig `json:"FixedResponseConfig,omitempty" xml:"FixedResponseConfig,omitempty" type:"Struct"`
	// The list of destination server groups to which requests are forwarded. You can add up to five destination server groups in a forwarding rule.
	ForwardGroupConfig *CreateRuleRequestRuleActionsForwardGroupConfig `json:"ForwardGroupConfig,omitempty" xml:"ForwardGroupConfig,omitempty" type:"Struct"`
	// The configuration for inserting an HTTP header.
	InsertHeaderConfig *CreateRuleRequestRuleActionsInsertHeaderConfig `json:"InsertHeaderConfig,omitempty" xml:"InsertHeaderConfig,omitempty" type:"Struct"`
	// The execution order of the forwarding rule action. Valid values: **1*	- to **50000**. Actions are executed in ascending order of their values. The value cannot be empty and must be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Order *int32 `json:"Order,omitempty" xml:"Order,omitempty"`
	// The redirect configuration.
	//
	// > For the parameters in **RedirectConfig**, you cannot use default values for all parameters except **HttpCode**.
	RedirectConfig *CreateRuleRequestRuleActionsRedirectConfig `json:"RedirectConfig,omitempty" xml:"RedirectConfig,omitempty" type:"Struct"`
	// The configuration for removing an HTTP header.
	RemoveHeaderConfig *CreateRuleRequestRuleActionsRemoveHeaderConfig `json:"RemoveHeaderConfig,omitempty" xml:"RemoveHeaderConfig,omitempty" type:"Struct"`
	// The rewrite configuration.
	//
	// > If multiple actions are configured in the same forwarding rule, the **RewriteConfig*	- action must be used together with the **ForwardGroup*	- action type.
	RewriteConfig *CreateRuleRequestRuleActionsRewriteConfig `json:"RewriteConfig,omitempty" xml:"RewriteConfig,omitempty" type:"Struct"`
	// The traffic throttling configuration.
	TrafficLimitConfig *CreateRuleRequestRuleActionsTrafficLimitConfig `json:"TrafficLimitConfig,omitempty" xml:"TrafficLimitConfig,omitempty" type:"Struct"`
	// The traffic mirroring configuration.
	TrafficMirrorConfig *CreateRuleRequestRuleActionsTrafficMirrorConfig `json:"TrafficMirrorConfig,omitempty" xml:"TrafficMirrorConfig,omitempty" type:"Struct"`
	// The action type. Valid values:
	//
	// - **ForwardGroup**: forward requests to multiple virtual services.
	//
	// - **Redirect**: redirect requests.
	//
	// - **FixedResponse**: return a fixed response.
	//
	// - **Rewrite**: rewrite requests.
	//
	// - **InsertHeader**: insert an HTTP header.
	//
	// - **RemoveHeader**: delete an HTTP header.
	//
	// - **TrafficLimit**: limit traffic.
	//
	// - **TrafficMirror**: mirror traffic.
	//
	// - **Cors**: configure cross-origin resource sharing (CORS).
	//
	// > A forwarding rule must contain at least one **ForwardGroup**, **Redirect**, or **FixedResponse*	- action. If it is used together with other action types, it must be executed last.
	//
	// This parameter is required.
	//
	// example:
	//
	// ForwardGroup
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateRuleRequestRuleActions) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActions) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActions) GetCorsConfig() *CreateRuleRequestRuleActionsCorsConfig {
	return s.CorsConfig
}

func (s *CreateRuleRequestRuleActions) GetFixedResponseConfig() *CreateRuleRequestRuleActionsFixedResponseConfig {
	return s.FixedResponseConfig
}

func (s *CreateRuleRequestRuleActions) GetForwardGroupConfig() *CreateRuleRequestRuleActionsForwardGroupConfig {
	return s.ForwardGroupConfig
}

func (s *CreateRuleRequestRuleActions) GetInsertHeaderConfig() *CreateRuleRequestRuleActionsInsertHeaderConfig {
	return s.InsertHeaderConfig
}

func (s *CreateRuleRequestRuleActions) GetOrder() *int32 {
	return s.Order
}

func (s *CreateRuleRequestRuleActions) GetRedirectConfig() *CreateRuleRequestRuleActionsRedirectConfig {
	return s.RedirectConfig
}

func (s *CreateRuleRequestRuleActions) GetRemoveHeaderConfig() *CreateRuleRequestRuleActionsRemoveHeaderConfig {
	return s.RemoveHeaderConfig
}

func (s *CreateRuleRequestRuleActions) GetRewriteConfig() *CreateRuleRequestRuleActionsRewriteConfig {
	return s.RewriteConfig
}

func (s *CreateRuleRequestRuleActions) GetTrafficLimitConfig() *CreateRuleRequestRuleActionsTrafficLimitConfig {
	return s.TrafficLimitConfig
}

func (s *CreateRuleRequestRuleActions) GetTrafficMirrorConfig() *CreateRuleRequestRuleActionsTrafficMirrorConfig {
	return s.TrafficMirrorConfig
}

func (s *CreateRuleRequestRuleActions) GetType() *string {
	return s.Type
}

func (s *CreateRuleRequestRuleActions) SetCorsConfig(v *CreateRuleRequestRuleActionsCorsConfig) *CreateRuleRequestRuleActions {
	s.CorsConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetFixedResponseConfig(v *CreateRuleRequestRuleActionsFixedResponseConfig) *CreateRuleRequestRuleActions {
	s.FixedResponseConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetForwardGroupConfig(v *CreateRuleRequestRuleActionsForwardGroupConfig) *CreateRuleRequestRuleActions {
	s.ForwardGroupConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetInsertHeaderConfig(v *CreateRuleRequestRuleActionsInsertHeaderConfig) *CreateRuleRequestRuleActions {
	s.InsertHeaderConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetOrder(v int32) *CreateRuleRequestRuleActions {
	s.Order = &v
	return s
}

func (s *CreateRuleRequestRuleActions) SetRedirectConfig(v *CreateRuleRequestRuleActionsRedirectConfig) *CreateRuleRequestRuleActions {
	s.RedirectConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetRemoveHeaderConfig(v *CreateRuleRequestRuleActionsRemoveHeaderConfig) *CreateRuleRequestRuleActions {
	s.RemoveHeaderConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetRewriteConfig(v *CreateRuleRequestRuleActionsRewriteConfig) *CreateRuleRequestRuleActions {
	s.RewriteConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetTrafficLimitConfig(v *CreateRuleRequestRuleActionsTrafficLimitConfig) *CreateRuleRequestRuleActions {
	s.TrafficLimitConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetTrafficMirrorConfig(v *CreateRuleRequestRuleActionsTrafficMirrorConfig) *CreateRuleRequestRuleActions {
	s.TrafficMirrorConfig = v
	return s
}

func (s *CreateRuleRequestRuleActions) SetType(v string) *CreateRuleRequestRuleActions {
	s.Type = &v
	return s
}

func (s *CreateRuleRequestRuleActions) Validate() error {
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

type CreateRuleRequestRuleActionsCorsConfig struct {
	// Specifies whether to allow credentials. Valid values:
	//
	// - **on**: yes.
	//
	// - **off**: no.
	//
	// example:
	//
	// on
	AllowCredentials *string `json:"AllowCredentials,omitempty" xml:"AllowCredentials,omitempty"`
	// The list of allowed cross-origin headers.
	AllowHeaders []*string `json:"AllowHeaders,omitempty" xml:"AllowHeaders,omitempty" type:"Repeated"`
	// The allowed HTTP methods for cross-origin requests.
	AllowMethods []*string `json:"AllowMethods,omitempty" xml:"AllowMethods,omitempty" type:"Repeated"`
	// The list of allowed origins. You can specify a single asterisk (`*`) or one or more values.
	//
	// - Each value must start with `http://` or `https://`, followed by a valid domain name or a first-level wildcard domain name (example: `http://*.test.abc.example.com`).
	//
	// - You can omit the port or specify a port in the range of **1*	- to **65535**.
	AllowOrigin []*string `json:"AllowOrigin,omitempty" xml:"AllowOrigin,omitempty" type:"Repeated"`
	// The list of exposed headers.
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

func (s CreateRuleRequestRuleActionsCorsConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsCorsConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetAllowCredentials() *string {
	return s.AllowCredentials
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetAllowHeaders() []*string {
	return s.AllowHeaders
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetAllowMethods() []*string {
	return s.AllowMethods
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetAllowOrigin() []*string {
	return s.AllowOrigin
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetExposeHeaders() []*string {
	return s.ExposeHeaders
}

func (s *CreateRuleRequestRuleActionsCorsConfig) GetMaxAge() *int64 {
	return s.MaxAge
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetAllowCredentials(v string) *CreateRuleRequestRuleActionsCorsConfig {
	s.AllowCredentials = &v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetAllowHeaders(v []*string) *CreateRuleRequestRuleActionsCorsConfig {
	s.AllowHeaders = v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetAllowMethods(v []*string) *CreateRuleRequestRuleActionsCorsConfig {
	s.AllowMethods = v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetAllowOrigin(v []*string) *CreateRuleRequestRuleActionsCorsConfig {
	s.AllowOrigin = v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetExposeHeaders(v []*string) *CreateRuleRequestRuleActionsCorsConfig {
	s.ExposeHeaders = v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) SetMaxAge(v int64) *CreateRuleRequestRuleActionsCorsConfig {
	s.MaxAge = &v
	return s
}

func (s *CreateRuleRequestRuleActionsCorsConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsFixedResponseConfig struct {
	// The fixed content to return. The maximum size is 1 KB. Only ASCII characters are supported.
	//
	// example:
	//
	// dssacav
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The format of the fixed content to return. Valid values: **text/plain**, **text/css**, **text/html**, **application/javascript**, and **application/json**.
	//
	// example:
	//
	// text/plain
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The HTTP status code to return. Only numeric strings in the format of **2xx**, **4xx**, or **5xx*	- are supported, where **x*	- represents any digit.
	//
	// example:
	//
	// 200
	HttpCode *string `json:"HttpCode,omitempty" xml:"HttpCode,omitempty"`
}

func (s CreateRuleRequestRuleActionsFixedResponseConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsFixedResponseConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) GetContent() *string {
	return s.Content
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) GetContentType() *string {
	return s.ContentType
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) SetContent(v string) *CreateRuleRequestRuleActionsFixedResponseConfig {
	s.Content = &v
	return s
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) SetContentType(v string) *CreateRuleRequestRuleActionsFixedResponseConfig {
	s.ContentType = &v
	return s
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) SetHttpCode(v string) *CreateRuleRequestRuleActionsFixedResponseConfig {
	s.HttpCode = &v
	return s
}

func (s *CreateRuleRequestRuleActionsFixedResponseConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsForwardGroupConfig struct {
	// The session persistence configuration across server groups.
	ServerGroupStickySession *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession `json:"ServerGroupStickySession,omitempty" xml:"ServerGroupStickySession,omitempty" type:"Struct"`
	// The list of destination server groups to which requests are forwarded. You can add up to five destination server groups in a forwarding rule.
	ServerGroupTuples []*CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleActionsForwardGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsForwardGroupConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfig) GetServerGroupStickySession() *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession {
	return s.ServerGroupStickySession
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfig) GetServerGroupTuples() []*CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfig) SetServerGroupStickySession(v *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) *CreateRuleRequestRuleActionsForwardGroupConfig {
	s.ServerGroupStickySession = v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfig) SetServerGroupTuples(v []*CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) *CreateRuleRequestRuleActionsForwardGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfig) Validate() error {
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

type CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession struct {
	// Specifies whether to enable session persistence. Valid values:
	//
	// - **true**: enables session persistence.
	//
	// - **false*	- (default): disables session persistence.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The timeout period. Unit: seconds. Valid values: **1*	- to **86400**. Default value: **1000**.
	//
	// example:
	//
	// 100
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) GetTimeout() *int32 {
	return s.Timeout
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) SetEnabled(v bool) *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Enabled = &v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) SetTimeout(v int32) *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Timeout = &v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupStickySession) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples struct {
	// The destination server group to which requests are forwarded.
	//
	// example:
	//
	// sgp-k86c1ov501id6p****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The weight. A greater value indicates a higher weight, which means that more requests are forwarded to the server group. Valid values: **0*	- to **100**.
	//
	// - If only one destination server group is specified and the weight is not specified, the default value is **100**.
	//
	// - If more than one destination server group is specified, you must specify the weight for each server group.
	//
	// example:
	//
	// 100
	Weight *int32 `json:"Weight,omitempty" xml:"Weight,omitempty"`
}

func (s CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) GetWeight() *int32 {
	return s.Weight
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) SetServerGroupId(v string) *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) SetWeight(v int32) *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples {
	s.Weight = &v
	return s
}

func (s *CreateRuleRequestRuleActionsForwardGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsInsertHeaderConfig struct {
	// The name of the header to insert. The name must be 1 to 40 characters in length and can contain letters, digits, underscores (_), and hyphens (-). Header names in **InsertHeaderConfig*	- must be unique.
	//
	// > You cannot set the header name to any of the following fields (case-insensitive): `slb-id`, `slb-ip`, `x-forwarded-for`, `x-forwarded-proto`, `x-forwarded-eip`, `x-forwarded-port`, `x-forwarded-client-srcport`, `connection`, `upgrade`, `content-length`, `transfer-encoding`, `keep-alive`, `te`, `host`, `cookie`, `remoteip`, `authority`, and `x-forwarded-host`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the header to insert.
	//
	// - If **ValueType*	- is set to **SystemDefined**, valid values are:
	//
	//     - **ClientSrcPort**: the client port.
	//
	//     - **ClientSrcIp**: the client IP address.
	//
	//     - **Protocol**: the protocol used by the client request (HTTP or HTTPS).
	//
	//     - **SLBId**: the instance ID of the application load balancing instance.
	//
	//     - **SLBPort**: the listener port of the application load balancing instance.
	//
	// - If **ValueType*	- is set to **UserDefined**, you can customize the header value. The value must be 1 to 128 characters in length and can contain asterisks (*), question marks (?), and printable ASCII characters whose ASCII values are `ch >= 32 && ch < 127`. Double quotation marks (") are not supported. The value cannot start or end with a space, and cannot end with a backslash (\).
	//
	// - If **ValueType*	- is set to **ReferenceHeader**, you can reference a field in the request header. The value must be 1 to 128 characters in length and can contain lowercase letters, digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// UserDefined
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The content type of the header field. Valid values:
	//
	// - **UserDefined**: a custom header value.
	//
	// - **ReferenceHeader**: a referenced value from a field in the request header.
	//
	// - **SystemDefined**: a system-defined header value.
	//
	// example:
	//
	// UserDefined
	ValueType *string `json:"ValueType,omitempty" xml:"ValueType,omitempty"`
}

func (s CreateRuleRequestRuleActionsInsertHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsInsertHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) GetValue() *string {
	return s.Value
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) GetValueType() *string {
	return s.ValueType
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) SetKey(v string) *CreateRuleRequestRuleActionsInsertHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) SetValue(v string) *CreateRuleRequestRuleActionsInsertHeaderConfig {
	s.Value = &v
	return s
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) SetValueType(v string) *CreateRuleRequestRuleActionsInsertHeaderConfig {
	s.ValueType = &v
	return s
}

func (s *CreateRuleRequestRuleActionsInsertHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsRedirectConfig struct {
	// The host to which requests are redirected. Valid values:
	//
	// - **${host}*	- (default): If this value is used, it cannot be concatenated with other characters.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The hostname must be 3 to 256 characters in length and can contain lowercase letters, digits, hyphens (-), periods (.), asterisks (*), equal signs (=), tildes (~), underscores (_), plus signs (+), backslashes (\), carets (^), exclamation marks (!), dollar signs ($), ampersands (&), vertical bars (|), parentheses (()), square brackets ([]), and question marks (?).
	//
	//     - The hostname must contain at least one period (.), and the period (.) cannot be at the beginning or end.
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-). The leftmost `domainlabel` can be an asterisk (*).
	//
	//     - A hyphen (-) cannot be at the beginning or end of other domain labels.
	//
	//     - Asterisks (*) and question marks (?) can appear anywhere in a domain label.
	//
	// example:
	//
	// ${host}
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The HTTP status code for the redirect. Valid values: **301**, **302**, **303**, **307**, and **308**.
	//
	// example:
	//
	// 301
	HttpCode *string `json:"HttpCode,omitempty" xml:"HttpCode,omitempty"`
	// The path to which requests are redirected. Valid values:
	//
	// - **${path}*	- (default): You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. These variables can be used together or concatenated with strings within the allowed character set listed below.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The path must be 1 to 256 characters in length and is case-sensitive. Asterisks (*) and question marks (?) are supported as wildcards.
	//
	//     - The path must start with a forward slash (/) and can contain letters, digits, and the following special characters: `$-_.+/&~@:\"*?`. The following characters are not supported: `"`, `%`, `#`, `;`, `!`, `(`, `)`, `[`, `]`, `^`, `,`, and `\`. Asterisks (*) and question marks (?) are also supported.
	//
	// example:
	//
	// /test
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The port to which requests are redirected. Valid values:
	//
	// - **${port}*	- (default): This value cannot be used together with other characters.
	//
	// - Other values: **1*	- to **63335**.
	//
	// example:
	//
	// 10
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The protocol to which requests are redirected. Valid values:
	//
	// - **${protocol}*	- (default): This value can only be used independently and cannot be modified or concatenated with other characters.
	//
	// - **HTTP**
	//
	// - **HTTPS**
	//
	// >
	//
	// > - HTTPS listeners support redirection only to the HTTPS protocol.
	//
	// > - HTTP listeners support redirection to both HTTP and HTTPS protocols.
	//
	// example:
	//
	// HTTP
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The query string to which requests are redirected. Valid values:
	//
	// - **${query}*	- (default): You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. These variables can be used together or concatenated with strings within the allowed character set listed below.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The query string must be 1 to 128 characters in length.
	//
	//     - Visible characters are supported. Spaces and ``#[]{}\|<>"`` are not supported. Letters must be lowercase.
	//
	// example:
	//
	// ${query}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s CreateRuleRequestRuleActionsRedirectConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsRedirectConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetHost() *string {
	return s.Host
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetPath() *string {
	return s.Path
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetPort() *string {
	return s.Port
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) GetQuery() *string {
	return s.Query
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetHost(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.Host = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetHttpCode(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.HttpCode = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetPath(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.Path = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetPort(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.Port = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetProtocol(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.Protocol = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) SetQuery(v string) *CreateRuleRequestRuleActionsRedirectConfig {
	s.Query = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRedirectConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsRemoveHeaderConfig struct {
	// The name of the header to remove. The name must be 1 to 40 characters in length and can contain letters, digits, underscores (_), and hyphens (-). Header names in RemoveHeader must be unique.
	//
	// - Request direction (when Direction is set to Request): You cannot set the header name to any of the following fields (case-insensitive): `slb-id`, `slb-ip`, `x-forwarded-for`, `x-forwarded-proto`, `x-forwarded-eip`, `x-forwarded-port`, `x-forwarded-client-srcport`, `connection`, `upgrade`, `content-length`, `transfer-encoding`, `keep-alive`, `te`, `host`, `cookie`, `remoteip`, `authority`, and `x-forwarded-host`.
	//
	// - Response direction (when Direction is set to Response): You cannot set the header name to any of the following fields (case-insensitive): `connection`, `upgrade`, `content-length`, and `transfer-encoding`.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
}

func (s CreateRuleRequestRuleActionsRemoveHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsRemoveHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsRemoveHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleActionsRemoveHeaderConfig) SetKey(v string) *CreateRuleRequestRuleActionsRemoveHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRemoveHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsRewriteConfig struct {
	// The destination host for the internal rewrite. Valid values:
	//
	// - **${host}*	- (default): This value cannot be concatenated with other characters.
	//
	// - Other values: The character format requirements are as follows:
	//
	//     - The hostname must be 3 to 256 characters in length and can contain lowercase letters, digits, hyphens (-), periods (.), asterisks (*), equal signs (=), tildes (~), underscores (_), plus signs (+), backslashes (\), carets (^), exclamation marks (!), dollar signs ($), ampersands (&), vertical bars (|), parentheses (()), square brackets ([]), and question marks (?).
	//
	//     - The hostname must contain at least one period (.), and the period (.) cannot be at the beginning or end.
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-). The leftmost `domainlabel` can be an asterisk (*).
	//
	//     - A hyphen (-) cannot be at the beginning or end of other domain labels. Asterisks (*) and question marks (?) can appear anywhere in a domain label.
	//
	// example:
	//
	// www.example.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The path to which requests are redirected. Valid values:
	//
	// - **${path}*	- (default): You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. These variables can be used together or concatenated with strings within the allowed character set listed below.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The path must be 1 to 256 characters in length and is case-sensitive. Asterisks (*) and question marks (?) are supported as wildcards.
	//
	//     - The path must start with a forward slash (/) and can contain letters, digits, and the following special characters: `$-_.+/&~@:\"*?`. The following characters are not supported: `"`, `%`, `#`, `;`, `!`, `(`, `)`, `[`, `]`, `^`, `,`, and `\`. Asterisks (*) and question marks (?) are also supported.
	//
	// example:
	//
	// /tsdf
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The query string for the internal rewrite. Valid values:
	//
	// - **${query}*	- (default): You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. These variables can be used together or concatenated with strings within the allowed character set listed below.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The query string must be 1 to 128 characters in length.
	//
	//     - Visible characters are supported. Spaces and ``#[]{}\|<>"`` are not supported. Letters must be lowercase.
	//
	// example:
	//
	// ${query}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s CreateRuleRequestRuleActionsRewriteConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsRewriteConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) GetHost() *string {
	return s.Host
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) GetPath() *string {
	return s.Path
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) GetQuery() *string {
	return s.Query
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) SetHost(v string) *CreateRuleRequestRuleActionsRewriteConfig {
	s.Host = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) SetPath(v string) *CreateRuleRequestRuleActionsRewriteConfig {
	s.Path = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) SetQuery(v string) *CreateRuleRequestRuleActionsRewriteConfig {
	s.Query = &v
	return s
}

func (s *CreateRuleRequestRuleActionsRewriteConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsTrafficLimitConfig struct {
	// The number of queries per second from a single IP address. Valid values: **1*	- to **1000000**.
	//
	// > If the **QPS*	- parameter is also configured, the value of **PerIpQps*	- must be less than the value of **QPS**.
	//
	// example:
	//
	// 80
	PerIpQps *int32 `json:"PerIpQps,omitempty" xml:"PerIpQps,omitempty"`
	// The number of queries per second (QPS). Valid values: **1*	- to **1000000**.
	//
	// example:
	//
	// 100
	QPS *int32 `json:"QPS,omitempty" xml:"QPS,omitempty"`
}

func (s CreateRuleRequestRuleActionsTrafficLimitConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsTrafficLimitConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsTrafficLimitConfig) GetPerIpQps() *int32 {
	return s.PerIpQps
}

func (s *CreateRuleRequestRuleActionsTrafficLimitConfig) GetQPS() *int32 {
	return s.QPS
}

func (s *CreateRuleRequestRuleActionsTrafficLimitConfig) SetPerIpQps(v int32) *CreateRuleRequestRuleActionsTrafficLimitConfig {
	s.PerIpQps = &v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficLimitConfig) SetQPS(v int32) *CreateRuleRequestRuleActionsTrafficLimitConfig {
	s.QPS = &v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficLimitConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleActionsTrafficMirrorConfig struct {
	// The configuration for mirroring traffic to a server group.
	MirrorGroupConfig *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig `json:"MirrorGroupConfig,omitempty" xml:"MirrorGroupConfig,omitempty" type:"Struct"`
	// The target type for traffic mirroring. Valid values:
	//
	// - **ForwardGroupMirror**: mirrors traffic to a server group.
	//
	// example:
	//
	// ForwardGroupMirror
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfig) GetMirrorGroupConfig() *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	return s.MirrorGroupConfig
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfig) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfig) SetMirrorGroupConfig(v *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) *CreateRuleRequestRuleActionsTrafficMirrorConfig {
	s.MirrorGroupConfig = v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfig) SetTargetType(v string) *CreateRuleRequestRuleActionsTrafficMirrorConfig {
	s.TargetType = &v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfig) Validate() error {
	if s.MirrorGroupConfig != nil {
		if err := s.MirrorGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig struct {
	// The configuration for mirroring traffic to a server group.
	ServerGroupTuples []*CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) GetServerGroupTuples() []*CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) SetServerGroupTuples(v []*CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfig) Validate() error {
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

type CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples struct {
	// The ID of the server group.
	//
	// example:
	//
	// sgp-00mkgijak0w4qgz9****
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) SetServerGroupId(v string) *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *CreateRuleRequestRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditions struct {
	// The cookie configuration.
	CookieConfig *CreateRuleRequestRuleConditionsCookieConfig `json:"CookieConfig,omitempty" xml:"CookieConfig,omitempty" type:"Struct"`
	// The header field configuration.
	HeaderConfig *CreateRuleRequestRuleConditionsHeaderConfig `json:"HeaderConfig,omitempty" xml:"HeaderConfig,omitempty" type:"Struct"`
	// The host configuration.
	HostConfig *CreateRuleRequestRuleConditionsHostConfig `json:"HostConfig,omitempty" xml:"HostConfig,omitempty" type:"Struct"`
	// The request method configuration.
	MethodConfig *CreateRuleRequestRuleConditionsMethodConfig `json:"MethodConfig,omitempty" xml:"MethodConfig,omitempty" type:"Struct"`
	// The forwarding path configuration.
	PathConfig *CreateRuleRequestRuleConditionsPathConfig `json:"PathConfig,omitempty" xml:"PathConfig,omitempty" type:"Struct"`
	// The query string configuration.
	QueryStringConfig *CreateRuleRequestRuleConditionsQueryStringConfig `json:"QueryStringConfig,omitempty" xml:"QueryStringConfig,omitempty" type:"Struct"`
	// The header condition configuration.
	ResponseHeaderConfig *CreateRuleRequestRuleConditionsResponseHeaderConfig `json:"ResponseHeaderConfig,omitempty" xml:"ResponseHeaderConfig,omitempty" type:"Struct"`
	// The response status code configuration.
	ResponseStatusCodeConfig *CreateRuleRequestRuleConditionsResponseStatusCodeConfig `json:"ResponseStatusCodeConfig,omitempty" xml:"ResponseStatusCodeConfig,omitempty" type:"Struct"`
	// The source IP-based service traffic matching configuration. Required and valid only when **Type*	- is set to **SourceIP**.
	SourceIpConfig *CreateRuleRequestRuleConditionsSourceIpConfig `json:"SourceIpConfig,omitempty" xml:"SourceIpConfig,omitempty" type:"Struct"`
	// The forwarding rule type. Valid values:
	//
	// - **Host**: Host.
	//
	// - **Path**: Path.
	//
	// - **Header**: HTTP header fields.
	//
	// - **QueryString**: Query string.
	//
	// - **Method**: Request method.
	//
	// - **Cookie**: Cookie.
	//
	// - **SourceIp**: Source IP address.
	//
	// - **ResponseHeader**: Response HTTP header fields.
	//
	// - **ResponseStatusCode**: Response status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// Host
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateRuleRequestRuleConditions) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditions) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditions) GetCookieConfig() *CreateRuleRequestRuleConditionsCookieConfig {
	return s.CookieConfig
}

func (s *CreateRuleRequestRuleConditions) GetHeaderConfig() *CreateRuleRequestRuleConditionsHeaderConfig {
	return s.HeaderConfig
}

func (s *CreateRuleRequestRuleConditions) GetHostConfig() *CreateRuleRequestRuleConditionsHostConfig {
	return s.HostConfig
}

func (s *CreateRuleRequestRuleConditions) GetMethodConfig() *CreateRuleRequestRuleConditionsMethodConfig {
	return s.MethodConfig
}

func (s *CreateRuleRequestRuleConditions) GetPathConfig() *CreateRuleRequestRuleConditionsPathConfig {
	return s.PathConfig
}

func (s *CreateRuleRequestRuleConditions) GetQueryStringConfig() *CreateRuleRequestRuleConditionsQueryStringConfig {
	return s.QueryStringConfig
}

func (s *CreateRuleRequestRuleConditions) GetResponseHeaderConfig() *CreateRuleRequestRuleConditionsResponseHeaderConfig {
	return s.ResponseHeaderConfig
}

func (s *CreateRuleRequestRuleConditions) GetResponseStatusCodeConfig() *CreateRuleRequestRuleConditionsResponseStatusCodeConfig {
	return s.ResponseStatusCodeConfig
}

func (s *CreateRuleRequestRuleConditions) GetSourceIpConfig() *CreateRuleRequestRuleConditionsSourceIpConfig {
	return s.SourceIpConfig
}

func (s *CreateRuleRequestRuleConditions) GetType() *string {
	return s.Type
}

func (s *CreateRuleRequestRuleConditions) SetCookieConfig(v *CreateRuleRequestRuleConditionsCookieConfig) *CreateRuleRequestRuleConditions {
	s.CookieConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetHeaderConfig(v *CreateRuleRequestRuleConditionsHeaderConfig) *CreateRuleRequestRuleConditions {
	s.HeaderConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetHostConfig(v *CreateRuleRequestRuleConditionsHostConfig) *CreateRuleRequestRuleConditions {
	s.HostConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetMethodConfig(v *CreateRuleRequestRuleConditionsMethodConfig) *CreateRuleRequestRuleConditions {
	s.MethodConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetPathConfig(v *CreateRuleRequestRuleConditionsPathConfig) *CreateRuleRequestRuleConditions {
	s.PathConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetQueryStringConfig(v *CreateRuleRequestRuleConditionsQueryStringConfig) *CreateRuleRequestRuleConditions {
	s.QueryStringConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetResponseHeaderConfig(v *CreateRuleRequestRuleConditionsResponseHeaderConfig) *CreateRuleRequestRuleConditions {
	s.ResponseHeaderConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetResponseStatusCodeConfig(v *CreateRuleRequestRuleConditionsResponseStatusCodeConfig) *CreateRuleRequestRuleConditions {
	s.ResponseStatusCodeConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetSourceIpConfig(v *CreateRuleRequestRuleConditionsSourceIpConfig) *CreateRuleRequestRuleConditions {
	s.SourceIpConfig = v
	return s
}

func (s *CreateRuleRequestRuleConditions) SetType(v string) *CreateRuleRequestRuleConditions {
	s.Type = &v
	return s
}

func (s *CreateRuleRequestRuleConditions) Validate() error {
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

type CreateRuleRequestRuleConditionsCookieConfig struct {
	// The list of cookie values.
	Values []*CreateRuleRequestRuleConditionsCookieConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsCookieConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsCookieConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsCookieConfig) GetValues() []*CreateRuleRequestRuleConditionsCookieConfigValues {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsCookieConfig) SetValues(v []*CreateRuleRequestRuleConditionsCookieConfigValues) *CreateRuleRequestRuleConditionsCookieConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsCookieConfig) Validate() error {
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

type CreateRuleRequestRuleConditionsCookieConfigValues struct {
	// The cookie key.
	//
	// - Must be 1 to 100 characters in length.
	//
	// - Supports visible characters, the asterisk (*) wildcard, and the half-width question mark (?). Letters must be lowercase.
	//
	// - Does not support spaces or the following characters: `;#[]{}\|<>&"`.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The cookie value.
	//
	// - Must be 1 to 100 characters in length.
	//
	// - Supports visible characters, the asterisk (*) wildcard, and the half-width question mark (?). Letters must be lowercase.
	//
	// - Does not support spaces or the following characters: `;#[]{}\|<>&"`.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRuleRequestRuleConditionsCookieConfigValues) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsCookieConfigValues) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsCookieConfigValues) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleConditionsCookieConfigValues) GetValue() *string {
	return s.Value
}

func (s *CreateRuleRequestRuleConditionsCookieConfigValues) SetKey(v string) *CreateRuleRequestRuleConditionsCookieConfigValues {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsCookieConfigValues) SetValue(v string) *CreateRuleRequestRuleConditionsCookieConfigValues {
	s.Value = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsCookieConfigValues) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsHeaderConfig struct {
	// The header field key.
	//
	// - Supports 1 to 40 characters.
	//
	// - Supports lowercase letters a to z, digits, hyphens (-), and underscores (_).
	//
	// - Does not support Cookie and Host.
	//
	// example:
	//
	// Port
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The list of header field values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleConditionsHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsHeaderConfig) SetKey(v string) *CreateRuleRequestRuleConditionsHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsHeaderConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsHeaderConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsHostConfig struct {
	// The list of hostnames.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsHostConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsHostConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsHostConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsHostConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsHostConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsHostConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsMethodConfig struct {
	// The list of request methods.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsMethodConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsMethodConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsMethodConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsMethodConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsMethodConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsMethodConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsPathConfig struct {
	// The list of forwarding paths.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsPathConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsPathConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsPathConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsPathConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsPathConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsPathConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsQueryStringConfig struct {
	// The list of query strings.
	Values []*CreateRuleRequestRuleConditionsQueryStringConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsQueryStringConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsQueryStringConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfig) GetValues() []*CreateRuleRequestRuleConditionsQueryStringConfigValues {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfig) SetValues(v []*CreateRuleRequestRuleConditionsQueryStringConfigValues) *CreateRuleRequestRuleConditionsQueryStringConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfig) Validate() error {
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

type CreateRuleRequestRuleConditionsQueryStringConfigValues struct {
	// The query string key.
	//
	// - Must be 1 to 100 characters in length.
	//
	// - Supports visible characters, wildcard asterisks (*), and half-width question marks (?). Letters must be lowercase. Does not support spaces or the following characters: `#[]{}\|<>&"`.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The query string value.
	//
	// - Must be 1 to 128 characters in length.
	//
	// - Supports lowercase letters, visible characters, wildcard asterisks (*), and half-width question marks (?). Does not support spaces or the following characters: `#[]{}\|<>&"`.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRuleRequestRuleConditionsQueryStringConfigValues) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsQueryStringConfigValues) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfigValues) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfigValues) GetValue() *string {
	return s.Value
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfigValues) SetKey(v string) *CreateRuleRequestRuleConditionsQueryStringConfigValues {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfigValues) SetValue(v string) *CreateRuleRequestRuleConditionsQueryStringConfigValues {
	s.Value = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsQueryStringConfigValues) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsResponseHeaderConfig struct {
	// The header field key.
	//
	// - Must be 1 to 40 characters in length.
	//
	// - Supports lowercase letters a to z, digits, hyphens (-), and underscores (_).
	//
	// - Does not support Cookie and Host.
	//
	// example:
	//
	// test
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The list of header field values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsResponseHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsResponseHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsResponseHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestRuleConditionsResponseHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsResponseHeaderConfig) SetKey(v string) *CreateRuleRequestRuleConditionsResponseHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestRuleConditionsResponseHeaderConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsResponseHeaderConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsResponseHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsResponseStatusCodeConfig struct {
	// The list of response status codes.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsResponseStatusCodeConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsResponseStatusCodeConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsResponseStatusCodeConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsResponseStatusCodeConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsResponseStatusCodeConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsResponseStatusCodeConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestRuleConditionsSourceIpConfig struct {
	// The list of source IP-based service traffic matching conditions.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRuleRequestRuleConditionsSourceIpConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestRuleConditionsSourceIpConfig) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestRuleConditionsSourceIpConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRuleRequestRuleConditionsSourceIpConfig) SetValues(v []*string) *CreateRuleRequestRuleConditionsSourceIpConfig {
	s.Values = v
	return s
}

func (s *CreateRuleRequestRuleConditionsSourceIpConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRuleRequestTag struct {
	// The tag key. Can be up to 128 characters in length. Cannot start with `aliyun` or `acs:`. Cannot contain `http://` or `https://`.
	//
	// example:
	//
	// env
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. Can be up to 128 characters in length. Cannot start with `aliyun` or `acs:`. Cannot contain `http://` or `https://`.
	//
	// example:
	//
	// product
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRuleRequestTag) String() string {
	return dara.Prettify(s)
}

func (s CreateRuleRequestTag) GoString() string {
	return s.String()
}

func (s *CreateRuleRequestTag) GetKey() *string {
	return s.Key
}

func (s *CreateRuleRequestTag) GetValue() *string {
	return s.Value
}

func (s *CreateRuleRequestTag) SetKey(v string) *CreateRuleRequestTag {
	s.Key = &v
	return s
}

func (s *CreateRuleRequestTag) SetValue(v string) *CreateRuleRequestTag {
	s.Value = &v
	return s
}

func (s *CreateRuleRequestTag) Validate() error {
	return dara.Validate(s)
}
