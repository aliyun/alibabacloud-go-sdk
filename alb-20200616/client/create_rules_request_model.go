// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateRulesRequest
	GetClientToken() *string
	SetDryRun(v bool) *CreateRulesRequest
	GetDryRun() *bool
	SetListenerId(v string) *CreateRulesRequest
	GetListenerId() *string
	SetRules(v []*CreateRulesRequestRules) *CreateRulesRequest
	GetRules() []*CreateRulesRequestRules
}

type CreateRulesRequest struct {
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can use the client to generate the value, but you must make sure that the value is unique among different requests. The client token can contain only ASCII characters.
	//
	// > If you do not set this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3FF3898
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform only a dry run. Valid values:
	//
	// - **true**: performs a dry run and does not create the forwarding rules. The system checks whether the required parameters are set, the request format is valid, and the service limits are met. If the request fails the dry run, the corresponding error code is returned. If the request passes the dry run, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, the system returns an HTTP 2xx status code and creates the forwarding rules.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The ID of the listener for the Application Load Balancing instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// lsn-l16uo9y******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The list of forwarding rules.
	//
	// This parameter is required.
	Rules []*CreateRulesRequestRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
}

func (s CreateRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequest) GoString() string {
	return s.String()
}

func (s *CreateRulesRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateRulesRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *CreateRulesRequest) GetListenerId() *string {
	return s.ListenerId
}

func (s *CreateRulesRequest) GetRules() []*CreateRulesRequestRules {
	return s.Rules
}

func (s *CreateRulesRequest) SetClientToken(v string) *CreateRulesRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateRulesRequest) SetDryRun(v bool) *CreateRulesRequest {
	s.DryRun = &v
	return s
}

func (s *CreateRulesRequest) SetListenerId(v string) *CreateRulesRequest {
	s.ListenerId = &v
	return s
}

func (s *CreateRulesRequest) SetRules(v []*CreateRulesRequestRules) *CreateRulesRequest {
	s.Rules = v
	return s
}

func (s *CreateRulesRequest) Validate() error {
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

type CreateRulesRequestRules struct {
	// The direction of the forwarding rule.
	//
	// example:
	//
	// Request
	Direction *string `json:"Direction,omitempty" xml:"Direction,omitempty"`
	// The priority of the forwarding rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// The list of forwarding rule actions.
	//
	// This parameter is required.
	RuleActions []*CreateRulesRequestRulesRuleActions `json:"RuleActions,omitempty" xml:"RuleActions,omitempty" type:"Repeated"`
	// The list of forwarding rule conditions.
	//
	// This parameter is required.
	RuleConditions []*CreateRulesRequestRulesRuleConditions `json:"RuleConditions,omitempty" xml:"RuleConditions,omitempty" type:"Repeated"`
	// The name of the forwarding rule.
	//
	// This parameter is required.
	//
	// example:
	//
	// rule-443-64
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The list of tags.
	Tag []*CreateRulesRequestRulesTag `json:"Tag,omitempty" xml:"Tag,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRules) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRules) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRules) GetDirection() *string {
	return s.Direction
}

func (s *CreateRulesRequestRules) GetPriority() *int32 {
	return s.Priority
}

func (s *CreateRulesRequestRules) GetRuleActions() []*CreateRulesRequestRulesRuleActions {
	return s.RuleActions
}

func (s *CreateRulesRequestRules) GetRuleConditions() []*CreateRulesRequestRulesRuleConditions {
	return s.RuleConditions
}

func (s *CreateRulesRequestRules) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateRulesRequestRules) GetTag() []*CreateRulesRequestRulesTag {
	return s.Tag
}

func (s *CreateRulesRequestRules) SetDirection(v string) *CreateRulesRequestRules {
	s.Direction = &v
	return s
}

func (s *CreateRulesRequestRules) SetPriority(v int32) *CreateRulesRequestRules {
	s.Priority = &v
	return s
}

func (s *CreateRulesRequestRules) SetRuleActions(v []*CreateRulesRequestRulesRuleActions) *CreateRulesRequestRules {
	s.RuleActions = v
	return s
}

func (s *CreateRulesRequestRules) SetRuleConditions(v []*CreateRulesRequestRulesRuleConditions) *CreateRulesRequestRules {
	s.RuleConditions = v
	return s
}

func (s *CreateRulesRequestRules) SetRuleName(v string) *CreateRulesRequestRules {
	s.RuleName = &v
	return s
}

func (s *CreateRulesRequestRules) SetTag(v []*CreateRulesRequestRulesTag) *CreateRulesRequestRules {
	s.Tag = v
	return s
}

func (s *CreateRulesRequestRules) Validate() error {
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

type CreateRulesRequestRulesRuleActions struct {
	// The CORS configuration.
	CorsConfig *CreateRulesRequestRulesRuleActionsCorsConfig `json:"CorsConfig,omitempty" xml:"CorsConfig,omitempty" type:"Struct"`
	// The configuration of the fixed response action.
	FixedResponseConfig *CreateRulesRequestRulesRuleActionsFixedResponseConfig `json:"FixedResponseConfig,omitempty" xml:"FixedResponseConfig,omitempty" type:"Struct"`
	// The configuration of the forward group action.
	ForwardGroupConfig *CreateRulesRequestRulesRuleActionsForwardGroupConfig `json:"ForwardGroupConfig,omitempty" xml:"ForwardGroupConfig,omitempty" type:"Struct"`
	// The configuration of the insert header action.
	InsertHeaderConfig *CreateRulesRequestRulesRuleActionsInsertHeaderConfig `json:"InsertHeaderConfig,omitempty" xml:"InsertHeaderConfig,omitempty" type:"Struct"`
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
	// > For the parameters in **RedirectConfig**, you cannot use the default values for all parameters except **HttpCode**.
	RedirectConfig *CreateRulesRequestRulesRuleActionsRedirectConfig `json:"RedirectConfig,omitempty" xml:"RedirectConfig,omitempty" type:"Struct"`
	// The configuration for removing an HTTP header.
	RemoveHeaderConfig *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig `json:"RemoveHeaderConfig,omitempty" xml:"RemoveHeaderConfig,omitempty" type:"Struct"`
	// The rewrite configuration.
	//
	// > If multiple actions are configured for the same forwarding rule, the **RewriteConfig*	- action must be used together with the **ForwardGroup*	- action type.
	RewriteConfig *CreateRulesRequestRulesRuleActionsRewriteConfig `json:"RewriteConfig,omitempty" xml:"RewriteConfig,omitempty" type:"Struct"`
	// The traffic throttling configuration.
	TrafficLimitConfig *CreateRulesRequestRulesRuleActionsTrafficLimitConfig `json:"TrafficLimitConfig,omitempty" xml:"TrafficLimitConfig,omitempty" type:"Struct"`
	// The traffic mirroring configuration.
	TrafficMirrorConfig *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig `json:"TrafficMirrorConfig,omitempty" xml:"TrafficMirrorConfig,omitempty" type:"Struct"`
	// The action type. Valid values:
	//
	// - **ForwardGroup**: forwards requests to multiple virtual services.
	//
	// - **Redirect**: redirects requests.
	//
	// - **FixedResponse**: returns a fixed response.
	//
	// - **Rewrite**: rewrites requests.
	//
	// - **InsertHeader**: inserts a header.
	//
	// - **RemoveHeader**: deletes a header.
	//
	// - **TrafficLimit**: limits traffic.
	//
	// - **TrafficMirror**: mirrors traffic.
	//
	// - **Cors**: configures cross-origin resource sharing (CORS).
	//
	// > A forwarding rule must contain at least one **ForwardGroup**, **Redirect**, or **FixedResponse*	- action. If other action types are configured, the **ForwardGroup**, **Redirect**, or **FixedResponse*	- action must be executed last.
	//
	// This parameter is required.
	//
	// example:
	//
	// ForwardGroup
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateRulesRequestRulesRuleActions) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActions) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActions) GetCorsConfig() *CreateRulesRequestRulesRuleActionsCorsConfig {
	return s.CorsConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetFixedResponseConfig() *CreateRulesRequestRulesRuleActionsFixedResponseConfig {
	return s.FixedResponseConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetForwardGroupConfig() *CreateRulesRequestRulesRuleActionsForwardGroupConfig {
	return s.ForwardGroupConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetInsertHeaderConfig() *CreateRulesRequestRulesRuleActionsInsertHeaderConfig {
	return s.InsertHeaderConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetOrder() *int32 {
	return s.Order
}

func (s *CreateRulesRequestRulesRuleActions) GetRedirectConfig() *CreateRulesRequestRulesRuleActionsRedirectConfig {
	return s.RedirectConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetRemoveHeaderConfig() *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig {
	return s.RemoveHeaderConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetRewriteConfig() *CreateRulesRequestRulesRuleActionsRewriteConfig {
	return s.RewriteConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetTrafficLimitConfig() *CreateRulesRequestRulesRuleActionsTrafficLimitConfig {
	return s.TrafficLimitConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetTrafficMirrorConfig() *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig {
	return s.TrafficMirrorConfig
}

func (s *CreateRulesRequestRulesRuleActions) GetType() *string {
	return s.Type
}

func (s *CreateRulesRequestRulesRuleActions) SetCorsConfig(v *CreateRulesRequestRulesRuleActionsCorsConfig) *CreateRulesRequestRulesRuleActions {
	s.CorsConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetFixedResponseConfig(v *CreateRulesRequestRulesRuleActionsFixedResponseConfig) *CreateRulesRequestRulesRuleActions {
	s.FixedResponseConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetForwardGroupConfig(v *CreateRulesRequestRulesRuleActionsForwardGroupConfig) *CreateRulesRequestRulesRuleActions {
	s.ForwardGroupConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetInsertHeaderConfig(v *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) *CreateRulesRequestRulesRuleActions {
	s.InsertHeaderConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetOrder(v int32) *CreateRulesRequestRulesRuleActions {
	s.Order = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetRedirectConfig(v *CreateRulesRequestRulesRuleActionsRedirectConfig) *CreateRulesRequestRulesRuleActions {
	s.RedirectConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetRemoveHeaderConfig(v *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) *CreateRulesRequestRulesRuleActions {
	s.RemoveHeaderConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetRewriteConfig(v *CreateRulesRequestRulesRuleActionsRewriteConfig) *CreateRulesRequestRulesRuleActions {
	s.RewriteConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetTrafficLimitConfig(v *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) *CreateRulesRequestRulesRuleActions {
	s.TrafficLimitConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetTrafficMirrorConfig(v *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) *CreateRulesRequestRulesRuleActions {
	s.TrafficMirrorConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) SetType(v string) *CreateRulesRequestRulesRuleActions {
	s.Type = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActions) Validate() error {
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

type CreateRulesRequestRulesRuleActionsCorsConfig struct {
	// Specifies whether to allow credentials. Valid values:
	//
	// - **on**: Yes.
	//
	// - **off**: No.
	//
	// example:
	//
	// on
	AllowCredentials *string `json:"AllowCredentials,omitempty" xml:"AllowCredentials,omitempty"`
	// The list of allowed headers for cross-origin requests.
	AllowHeaders []*string `json:"AllowHeaders,omitempty" xml:"AllowHeaders,omitempty" type:"Repeated"`
	// The allowed HTTP methods for cross-origin requests.
	AllowMethods []*string `json:"AllowMethods,omitempty" xml:"AllowMethods,omitempty" type:"Repeated"`
	// The allowed origins.
	AllowOrigin []*string `json:"AllowOrigin,omitempty" xml:"AllowOrigin,omitempty" type:"Repeated"`
	// The list of exposed headers.
	ExposeHeaders []*string `json:"ExposeHeaders,omitempty" xml:"ExposeHeaders,omitempty" type:"Repeated"`
	// The maximum cache duration of preflight requests in the browser. Unit: seconds.
	//
	// Valid values: **-1*	- to **172800**.
	//
	// example:
	//
	// 600
	MaxAge *int64 `json:"MaxAge,omitempty" xml:"MaxAge,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsCorsConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsCorsConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetAllowCredentials() *string {
	return s.AllowCredentials
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetAllowHeaders() []*string {
	return s.AllowHeaders
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetAllowMethods() []*string {
	return s.AllowMethods
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetAllowOrigin() []*string {
	return s.AllowOrigin
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetExposeHeaders() []*string {
	return s.ExposeHeaders
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) GetMaxAge() *int64 {
	return s.MaxAge
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetAllowCredentials(v string) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.AllowCredentials = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetAllowHeaders(v []*string) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.AllowHeaders = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetAllowMethods(v []*string) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.AllowMethods = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetAllowOrigin(v []*string) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.AllowOrigin = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetExposeHeaders(v []*string) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.ExposeHeaders = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) SetMaxAge(v int64) *CreateRulesRequestRulesRuleActionsCorsConfig {
	s.MaxAge = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsCorsConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsFixedResponseConfig struct {
	// The fixed content to be returned. The maximum size is 1 KB. Only ASCII characters are supported.
	//
	// example:
	//
	// test
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// The format of the fixed content to be returned. Valid values: **text/plain**, **text/css**, **text/html**, **application/javascript**, and **application/json**.
	//
	// example:
	//
	// text/plain
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The HTTP status code to be returned. Only numeric strings in the format of **2xx**, **4xx**, or **5xx*	- are supported, where **x*	- represents any digit.
	//
	// example:
	//
	// 200
	HttpCode *string `json:"HttpCode,omitempty" xml:"HttpCode,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsFixedResponseConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsFixedResponseConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) GetContent() *string {
	return s.Content
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) GetContentType() *string {
	return s.ContentType
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) SetContent(v string) *CreateRulesRequestRulesRuleActionsFixedResponseConfig {
	s.Content = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) SetContentType(v string) *CreateRulesRequestRulesRuleActionsFixedResponseConfig {
	s.ContentType = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) SetHttpCode(v string) *CreateRulesRequestRulesRuleActionsFixedResponseConfig {
	s.HttpCode = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsFixedResponseConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsForwardGroupConfig struct {
	// The session persistence across server groups.
	ServerGroupStickySession *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession `json:"ServerGroupStickySession,omitempty" xml:"ServerGroupStickySession,omitempty" type:"Struct"`
	// The list of destination server groups to which requests are forwarded.
	ServerGroupTuples []*CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfig) GetServerGroupStickySession() *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	return s.ServerGroupStickySession
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfig) GetServerGroupTuples() []*CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfig) SetServerGroupStickySession(v *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) *CreateRulesRequestRulesRuleActionsForwardGroupConfig {
	s.ServerGroupStickySession = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfig) SetServerGroupTuples(v []*CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) *CreateRulesRequestRulesRuleActionsForwardGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfig) Validate() error {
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

type CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession struct {
	// Specifies whether to enable session persistence. Valid values:
	//
	// - **true**: enables session persistence.
	//
	// - **false**: disables session persistence. This is the default value.
	//
	// example:
	//
	// false
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The timeout period. Unit: seconds. Valid values: **1*	- to **86400**. Default value: **1000**.
	//
	// example:
	//
	// 30
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) GetTimeout() *int32 {
	return s.Timeout
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) SetEnabled(v bool) *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Enabled = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) SetTimeout(v int32) *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession {
	s.Timeout = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupStickySession) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples struct {
	// The ID of the server group.
	//
	// example:
	//
	// sgp-ffm94ovy7lqw******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
	// The weight. A larger value indicates a higher weight, which means that more requests are forwarded to the server group. Valid values: **0*	- to **100**.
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

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) GetWeight() *int32 {
	return s.Weight
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) SetServerGroupId(v string) *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) SetWeight(v int32) *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples {
	s.Weight = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsForwardGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsInsertHeaderConfig struct {
	// The name of the header to be inserted. The name must be 1 to 40 characters in length, and can contain letters, digits, underscores (_), and hyphens (-). Header names in **InsertHeaderConfig*	- must be unique.
	//
	// > You cannot set the header name to any of the following fields (case-insensitive): `slb-id`, `slb-ip`, `x-forwarded-for`, `x-forwarded-proto`, `x-forwarded-eip`, `x-forwarded-port`, `x-forwarded-client-srcport`, `connection`, `upgrade`, `content-length`, `transfer-encoding`, `keep-alive`, `te`, `host`, `cookie`, `remoteip`, `authority`, and `x-forwarded-host`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The value of the header to be inserted.
	//
	// - If **ValueType*	- is set to **SystemDefined**, valid values are:
	//
	//     - **ClientSrcPort**: the client port.
	//
	//     - **ClientSrcIp**: the client IP address.
	//
	//     - **Protocol**: the protocol of the client request (HTTP or HTTPS).
	//
	//     - **SLBId**: the Application Load Balancing (ALB) instance ID.
	//
	//     - **SLBPort**: the listening port of the ALB instance.
	//
	// - If **ValueType*	- is set to **UserDefined**, you can customize the header value. The value must be 1 to 128 characters in length, and can contain asterisks (*), question marks (?), and printable characters with ASCII values from 32 to 127 (`ch >= 32 && ch < 127`). Double quotation marks (") are not supported. The value cannot start or end with a space, and cannot end with a backslash (\).
	//
	// - If **ValueType*	- is set to **ReferenceHeader**, you can reference a field in the request header. The value must be 1 to 128 characters in length, and can contain lowercase letters, digits, hyphens (-), and underscores (_).
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
	// The content type of the header field. Valid values:
	//
	// - **UserDefined**: a custom header value.
	//
	// - **ReferenceHeader**: a referenced field from the request header.
	//
	// - **SystemDefined**: a system-defined header value.
	//
	// example:
	//
	// SystemDefined
	ValueType *string `json:"ValueType,omitempty" xml:"ValueType,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsInsertHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsInsertHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) GetValue() *string {
	return s.Value
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) GetValueType() *string {
	return s.ValueType
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) SetKey(v string) *CreateRulesRequestRulesRuleActionsInsertHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) SetValue(v string) *CreateRulesRequestRulesRuleActionsInsertHeaderConfig {
	s.Value = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) SetValueType(v string) *CreateRulesRequestRulesRuleActionsInsertHeaderConfig {
	s.ValueType = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsInsertHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsRedirectConfig struct {
	// The host to which requests are redirected. Valid values:
	//
	// - **${host}**: the default value. If you use this value, you cannot concatenate it with other characters.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The hostname must be 3 to 256 characters in length, and can contain lowercase letters, digits, hyphens (-), periods (.), asterisks (*), equal signs (=), tildes (~), underscores (_), plus signs (+), backslashes (\), carets (^), exclamation marks (!), dollar signs ($), ampersands (&), vertical bars (|), parentheses (()), square brackets ([]), and question marks (?).
	//
	//     - The hostname must contain at least one period (.), and the period cannot be at the beginning or end of the hostname.
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-). The leftmost `domainlabel` can be an asterisk (*).
	//
	//     - A hyphen (-) cannot be at the beginning or end of any other domain label.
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
	// - **${path}**: The default value. You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. You can use these variables together or concatenate them with strings within the allowed character set.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The path must be 1 to 256 characters in length and is case-sensitive. Asterisks (*) and question marks (?) are supported as wildcards.
	//
	//     - The path must start with a forward slash (/). It can contain letters, digits, and the following special characters: `$-_.+/&~@:\"*?`. The following characters are not supported: `"%#;!()[]^,"\"`. Asterisks (*) and question marks (?) are also supported.
	//
	// example:
	//
	// /
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The port to which requests are redirected. Valid values:
	//
	// - **${port}**: the default value. You cannot concatenate this value with other characters.
	//
	// - Other values: **1*	- to **63335**.
	//
	// example:
	//
	// 443
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The protocol to which requests are redirected. Valid values:
	//
	// - **${protocol}**: the default value. If you use this value, it must be used independently and cannot be modified or concatenated with other characters.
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
	// HTTPS
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The query string to which requests are redirected. Valid values:
	//
	// - **${query}**: the default value. You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. You can use these variables together or concatenate them with strings within the allowed character set.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The query string must be 1 to 128 characters in length.
	//
	//     - Visible characters are supported. Spaces and `#[]{}\|<>"` are not supported. Letters must be lowercase.
	//
	// example:
	//
	// ${query}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsRedirectConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsRedirectConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetHost() *string {
	return s.Host
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetHttpCode() *string {
	return s.HttpCode
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetPath() *string {
	return s.Path
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetPort() *string {
	return s.Port
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) GetQuery() *string {
	return s.Query
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetHost(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.Host = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetHttpCode(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.HttpCode = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetPath(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.Path = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetPort(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.Port = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetProtocol(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.Protocol = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) SetQuery(v string) *CreateRulesRequestRulesRuleActionsRedirectConfig {
	s.Query = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRedirectConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsRemoveHeaderConfig struct {
	// The name of the header to remove. The name must be 1 to 40 characters in length and can contain letters, digits, underscores (_), and hyphens (-). Header names cannot be duplicated in RemoveHeader.
	//
	// - Request direction (when Direction is set to Request): The header name cannot be set to any of the following fields (case-insensitive): `slb-id`, `slb-ip`, `x-forwarded-for`, `x-forwarded-proto`, `x-forwarded-eip`, `x-forwarded-port`, `x-forwarded-client-srcport`, `connection`, `upgrade`, `content-length`, `transfer-encoding`, `keep-alive`, `te`, `host`, `cookie`, `remoteip`, `authority`, or `x-forwarded-host`.
	//
	// - Response direction (when Direction is set to Response): The header name cannot be set to any of the following fields (case-insensitive): `connection`, `upgrade`, `content-length`, or `transfer-encoding`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) SetKey(v string) *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRemoveHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsRewriteConfig struct {
	// The destination host for the internal rewrite. Valid values:
	//
	// - **${host}**: the default value. You cannot concatenate this value with other characters.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The hostname must be 3 to 256 characters in length, and can contain lowercase letters, digits, hyphens (-), periods (.), asterisks (*), equal signs (=), tildes (~), underscores (_), plus signs (+), backslashes (\), carets (^), exclamation marks (!), dollar signs ($), ampersands (&), vertical bars (|), parentheses (()), square brackets ([]), and question marks (?).
	//
	//     - The hostname must contain at least one period (.), and the period cannot be at the beginning or end of the hostname.
	//
	//     - The rightmost domain label can contain only letters and wildcards, and cannot contain digits or hyphens (-). The leftmost `domainlabel` can be an asterisk (*).
	//
	//     - A hyphen (-) cannot be at the beginning or end of any other domain label. Asterisks (*) and question marks (?) can appear anywhere in a domain label.
	//
	// example:
	//
	// www.rewrite.alb
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The path to which requests are redirected. Valid values:
	//
	// - **${path}**: The default value. You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. You can use these variables together or concatenate them with strings within the allowed character set.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The path must be 1 to 256 characters in length and is case-sensitive. Asterisks (*) and question marks (?) are supported as wildcards.
	//
	//     - The path must start with a forward slash (/). It can contain letters, digits, and the following special characters: `$-_.+/&~@:\"*?`. The following characters are not supported: `"%#;!()[]^,"\"`. Asterisks (*) and question marks (?) are also supported.
	//
	// example:
	//
	// /tea
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The query string for the internal rewrite. Valid values:
	//
	// - **${query}**: the default value. You can reference **${host}**, **${protocol}**, and **${port}**. Each variable can appear at most once. You can use these variables together or concatenate them with strings within the allowed character set.
	//
	// - Other values: The character set and format requirements are as follows:
	//
	//     - The query string must be 1 to 128 characters in length.
	//
	//     - Visible characters are supported. Spaces and `#[]{}\|<>"` are not supported. Letters must be lowercase.
	//
	// example:
	//
	// ${query}
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsRewriteConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsRewriteConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) GetHost() *string {
	return s.Host
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) GetPath() *string {
	return s.Path
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) GetQuery() *string {
	return s.Query
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) SetHost(v string) *CreateRulesRequestRulesRuleActionsRewriteConfig {
	s.Host = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) SetPath(v string) *CreateRulesRequestRulesRuleActionsRewriteConfig {
	s.Path = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) SetQuery(v string) *CreateRulesRequestRulesRuleActionsRewriteConfig {
	s.Query = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsRewriteConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsTrafficLimitConfig struct {
	// The number of queries per second from a single IP address. Valid values: **1*	- to **1000000**.
	//
	// > If the **QPS*	- parameter is also configured, the value of **PerIpQps*	- must be less than the value of **QPS**.
	//
	// example:
	//
	// 100
	PerIpQps *int32 `json:"PerIpQps,omitempty" xml:"PerIpQps,omitempty"`
	// The number of queries per second (QPS). Valid values: **1*	- to **1000000**.
	//
	// example:
	//
	// 5000
	QPS *int32 `json:"QPS,omitempty" xml:"QPS,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsTrafficLimitConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsTrafficLimitConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) GetPerIpQps() *int32 {
	return s.PerIpQps
}

func (s *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) GetQPS() *int32 {
	return s.QPS
}

func (s *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) SetPerIpQps(v int32) *CreateRulesRequestRulesRuleActionsTrafficLimitConfig {
	s.PerIpQps = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) SetQPS(v int32) *CreateRulesRequestRulesRuleActionsTrafficLimitConfig {
	s.QPS = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficLimitConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleActionsTrafficMirrorConfig struct {
	// The configuration for mirroring traffic to a server group.
	MirrorGroupConfig *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig `json:"MirrorGroupConfig,omitempty" xml:"MirrorGroupConfig,omitempty" type:"Struct"`
	// The target type for traffic mirroring. Valid values:
	//
	// - **ForwardGroupMirror**: mirrors traffic to a server group.
	//
	// example:
	//
	// ForwardGroupMirror
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) GetMirrorGroupConfig() *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	return s.MirrorGroupConfig
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) SetMirrorGroupConfig(v *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig {
	s.MirrorGroupConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) SetTargetType(v string) *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig {
	s.TargetType = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfig) Validate() error {
	if s.MirrorGroupConfig != nil {
		if err := s.MirrorGroupConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig struct {
	// The server group to which traffic is mirrored.
	ServerGroupTuples []*CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples `json:"ServerGroupTuples,omitempty" xml:"ServerGroupTuples,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) GetServerGroupTuples() []*CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	return s.ServerGroupTuples
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) SetServerGroupTuples(v []*CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig {
	s.ServerGroupTuples = v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfig) Validate() error {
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

type CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples struct {
	// The ID of the server group.
	//
	// example:
	//
	// sgp-u9cmf16iu69******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) SetServerGroupId(v string) *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples {
	s.ServerGroupId = &v
	return s
}

func (s *CreateRulesRequestRulesRuleActionsTrafficMirrorConfigMirrorGroupConfigServerGroupTuples) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditions struct {
	// The cookie condition configuration.
	CookieConfig *CreateRulesRequestRulesRuleConditionsCookieConfig `json:"CookieConfig,omitempty" xml:"CookieConfig,omitempty" type:"Struct"`
	// The HTTP header condition configuration.
	HeaderConfig *CreateRulesRequestRulesRuleConditionsHeaderConfig `json:"HeaderConfig,omitempty" xml:"HeaderConfig,omitempty" type:"Struct"`
	// The hostname condition configuration.
	HostConfig *CreateRulesRequestRulesRuleConditionsHostConfig `json:"HostConfig,omitempty" xml:"HostConfig,omitempty" type:"Struct"`
	// The HTTP request method condition configuration.
	MethodConfig *CreateRulesRequestRulesRuleConditionsMethodConfig `json:"MethodConfig,omitempty" xml:"MethodConfig,omitempty" type:"Struct"`
	// The path condition configuration.
	PathConfig *CreateRulesRequestRulesRuleConditionsPathConfig `json:"PathConfig,omitempty" xml:"PathConfig,omitempty" type:"Struct"`
	// The query string condition configuration.
	QueryStringConfig *CreateRulesRequestRulesRuleConditionsQueryStringConfig `json:"QueryStringConfig,omitempty" xml:"QueryStringConfig,omitempty" type:"Struct"`
	// The response HTTP header configuration.
	ResponseHeaderConfig *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig `json:"ResponseHeaderConfig,omitempty" xml:"ResponseHeaderConfig,omitempty" type:"Struct"`
	// The response status code configuration.
	ResponseStatusCodeConfig *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig `json:"ResponseStatusCodeConfig,omitempty" xml:"ResponseStatusCodeConfig,omitempty" type:"Struct"`
	// The configuration for matching service traffic based on source IP addresses.
	SourceIpConfig *CreateRulesRequestRulesRuleConditionsSourceIpConfig `json:"SourceIpConfig,omitempty" xml:"SourceIpConfig,omitempty" type:"Struct"`
	// The forwarding condition type. Valid values:
	//
	// - Host: Hostname.
	//
	// - Path: Path.
	//
	// - Header: HTTP header fields.
	//
	// - QueryString: Query character string.
	//
	// - Method: Request method.
	//
	// - Cookie: Cookie.
	//
	// - SourceIp: Source IP address.
	//
	// - ResponseHeader: Response HTTP header fields.
	//
	// - ResponseStatusCode: Response status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SourceIp
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s CreateRulesRequestRulesRuleConditions) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditions) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditions) GetCookieConfig() *CreateRulesRequestRulesRuleConditionsCookieConfig {
	return s.CookieConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetHeaderConfig() *CreateRulesRequestRulesRuleConditionsHeaderConfig {
	return s.HeaderConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetHostConfig() *CreateRulesRequestRulesRuleConditionsHostConfig {
	return s.HostConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetMethodConfig() *CreateRulesRequestRulesRuleConditionsMethodConfig {
	return s.MethodConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetPathConfig() *CreateRulesRequestRulesRuleConditionsPathConfig {
	return s.PathConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetQueryStringConfig() *CreateRulesRequestRulesRuleConditionsQueryStringConfig {
	return s.QueryStringConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetResponseHeaderConfig() *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig {
	return s.ResponseHeaderConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetResponseStatusCodeConfig() *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig {
	return s.ResponseStatusCodeConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetSourceIpConfig() *CreateRulesRequestRulesRuleConditionsSourceIpConfig {
	return s.SourceIpConfig
}

func (s *CreateRulesRequestRulesRuleConditions) GetType() *string {
	return s.Type
}

func (s *CreateRulesRequestRulesRuleConditions) SetCookieConfig(v *CreateRulesRequestRulesRuleConditionsCookieConfig) *CreateRulesRequestRulesRuleConditions {
	s.CookieConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetHeaderConfig(v *CreateRulesRequestRulesRuleConditionsHeaderConfig) *CreateRulesRequestRulesRuleConditions {
	s.HeaderConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetHostConfig(v *CreateRulesRequestRulesRuleConditionsHostConfig) *CreateRulesRequestRulesRuleConditions {
	s.HostConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetMethodConfig(v *CreateRulesRequestRulesRuleConditionsMethodConfig) *CreateRulesRequestRulesRuleConditions {
	s.MethodConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetPathConfig(v *CreateRulesRequestRulesRuleConditionsPathConfig) *CreateRulesRequestRulesRuleConditions {
	s.PathConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetQueryStringConfig(v *CreateRulesRequestRulesRuleConditionsQueryStringConfig) *CreateRulesRequestRulesRuleConditions {
	s.QueryStringConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetResponseHeaderConfig(v *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) *CreateRulesRequestRulesRuleConditions {
	s.ResponseHeaderConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetResponseStatusCodeConfig(v *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) *CreateRulesRequestRulesRuleConditions {
	s.ResponseStatusCodeConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetSourceIpConfig(v *CreateRulesRequestRulesRuleConditionsSourceIpConfig) *CreateRulesRequestRulesRuleConditions {
	s.SourceIpConfig = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) SetType(v string) *CreateRulesRequestRulesRuleConditions {
	s.Type = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditions) Validate() error {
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

type CreateRulesRequestRulesRuleConditionsCookieConfig struct {
	// The list of cookie key-value pairs.
	Values []*CreateRulesRequestRulesRuleConditionsCookieConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsCookieConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsCookieConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfig) GetValues() []*CreateRulesRequestRulesRuleConditionsCookieConfigValues {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfig) SetValues(v []*CreateRulesRequestRulesRuleConditionsCookieConfigValues) *CreateRulesRequestRulesRuleConditionsCookieConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfig) Validate() error {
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

type CreateRulesRequestRulesRuleConditionsCookieConfigValues struct {
	// The cookie condition key.
	//
	// - The key must be 1 to 100 characters in length.
	//
	// - The key can contain printable characters, asterisks (*), and question marks (?). Letters must be lowercase.
	//
	// - The key cannot contain spaces or the following characters: `;#[]{}\|<>&"`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The cookie condition value.
	//
	// - The value must be 1 to 100 characters in length.
	//
	// - The value can contain printable characters, asterisks (*), and question marks (?). Letters must be lowercase.
	//
	// - The value cannot contain spaces or the following characters: `;#[]{}\|<>&"`.
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRulesRequestRulesRuleConditionsCookieConfigValues) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsCookieConfigValues) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfigValues) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfigValues) GetValue() *string {
	return s.Value
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfigValues) SetKey(v string) *CreateRulesRequestRulesRuleConditionsCookieConfigValues {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfigValues) SetValue(v string) *CreateRulesRequestRulesRuleConditionsCookieConfigValues {
	s.Value = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsCookieConfigValues) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsHeaderConfig struct {
	// The HTTP header key.
	//
	// - The key must be 1 to 40 characters in length.
	//
	// - The key can contain letters, digits, hyphens (-), and underscores (_).
	//
	// - The key cannot be Cookie or Host.
	//
	// example:
	//
	// port
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The list of HTTP header values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleConditionsHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsHeaderConfig) SetKey(v string) *CreateRulesRequestRulesRuleConditionsHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsHeaderConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsHeaderConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsHostConfig struct {
	// The list of hostnames.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsHostConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsHostConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsHostConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsHostConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsHostConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsHostConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsMethodConfig struct {
	// The list of HTTP request methods.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsMethodConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsMethodConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsMethodConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsMethodConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsMethodConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsMethodConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsPathConfig struct {
	// The list of path conditions.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsPathConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsPathConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsPathConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsPathConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsPathConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsPathConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsQueryStringConfig struct {
	// The list of query string condition key-value pairs.
	Values []*CreateRulesRequestRulesRuleConditionsQueryStringConfigValues `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsQueryStringConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsQueryStringConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfig) GetValues() []*CreateRulesRequestRulesRuleConditionsQueryStringConfigValues {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfig) SetValues(v []*CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) *CreateRulesRequestRulesRuleConditionsQueryStringConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfig) Validate() error {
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

type CreateRulesRequestRulesRuleConditionsQueryStringConfigValues struct {
	// The query string condition key.
	//
	// - The key must be 1 to 100 characters in length.
	//
	// - The key can contain printable characters, asterisks (*), and question marks (?). Letters must be lowercase. Spaces and the following characters are not supported: `#[]{}\|<>&"`.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The query string condition value.
	//
	// - The value must be 1 to 128 characters in length.
	//
	// - The value can contain lowercase letters, printable characters, asterisks (*), and question marks (?). Spaces and the following characters are not supported: `#[]{}\|<>&"`.
	//
	// example:
	//
	// value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) GetValue() *string {
	return s.Value
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) SetKey(v string) *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) SetValue(v string) *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues {
	s.Value = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsQueryStringConfigValues) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsResponseHeaderConfig struct {
	// The response HTTP header key.
	//
	// - The key must be 1 to 40 characters in length.
	//
	// - The key can contain letters, digits, hyphens (-), and underscores (_).
	//
	// - The key cannot be Cookie or Host.
	//
	// example:
	//
	// key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The list of response HTTP header values.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) SetKey(v string) *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsResponseHeaderConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig struct {
	// The list of response status codes.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsResponseStatusCodeConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesRuleConditionsSourceIpConfig struct {
	// The source IP addresses used to match service traffic.
	Values []*string `json:"Values,omitempty" xml:"Values,omitempty" type:"Repeated"`
}

func (s CreateRulesRequestRulesRuleConditionsSourceIpConfig) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesRuleConditionsSourceIpConfig) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesRuleConditionsSourceIpConfig) GetValues() []*string {
	return s.Values
}

func (s *CreateRulesRequestRulesRuleConditionsSourceIpConfig) SetValues(v []*string) *CreateRulesRequestRulesRuleConditionsSourceIpConfig {
	s.Values = v
	return s
}

func (s *CreateRulesRequestRulesRuleConditionsSourceIpConfig) Validate() error {
	return dara.Validate(s)
}

type CreateRulesRequestRulesTag struct {
	// The tag key. It can be up to 128 characters in length, cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// example:
	//
	// test_tag_key
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value. It can be up to 128 characters in length, cannot start with aliyun or acs:, and cannot contain http:// or https://.
	//
	// example:
	//
	// test_tag_value
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s CreateRulesRequestRulesTag) String() string {
	return dara.Prettify(s)
}

func (s CreateRulesRequestRulesTag) GoString() string {
	return s.String()
}

func (s *CreateRulesRequestRulesTag) GetKey() *string {
	return s.Key
}

func (s *CreateRulesRequestRulesTag) GetValue() *string {
	return s.Value
}

func (s *CreateRulesRequestRulesTag) SetKey(v string) *CreateRulesRequestRulesTag {
	s.Key = &v
	return s
}

func (s *CreateRulesRequestRulesTag) SetValue(v string) *CreateRulesRequestRulesTag {
	s.Value = &v
	return s
}

func (s *CreateRulesRequestRulesTag) Validate() error {
	return dara.Validate(s)
}
