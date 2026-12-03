// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNetworkOptimizationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGrpc(v string) *CreateNetworkOptimizationRequest
	GetGrpc() *string
	SetHttp2Origin(v string) *CreateNetworkOptimizationRequest
	GetHttp2Origin() *string
	SetRule(v string) *CreateNetworkOptimizationRequest
	GetRule() *string
	SetRuleEnable(v string) *CreateNetworkOptimizationRequest
	GetRuleEnable() *string
	SetRuleName(v string) *CreateNetworkOptimizationRequest
	GetRuleName() *string
	SetSequence(v int32) *CreateNetworkOptimizationRequest
	GetSequence() *int32
	SetSiteId(v int64) *CreateNetworkOptimizationRequest
	GetSiteId() *int64
	SetSiteVersion(v int32) *CreateNetworkOptimizationRequest
	GetSiteVersion() *int32
	SetSmartRouting(v string) *CreateNetworkOptimizationRequest
	GetSmartRouting() *string
	SetUploadMaxFilesize(v string) *CreateNetworkOptimizationRequest
	GetUploadMaxFilesize() *string
	SetWebsocket(v string) *CreateNetworkOptimizationRequest
	GetWebsocket() *string
}

type CreateNetworkOptimizationRequest struct {
	// Specifies whether to enable gRPC. Default value: off. Valid values:
	//
	// - on: Enabled.
	//
	// - off: Disabled.
	//
	// example:
	//
	// on
	Grpc *string `json:"Grpc,omitempty" xml:"Grpc,omitempty"`
	// Specifies whether to enable HTTP/2 back-to-origin routing. Default value: off. Valid values:
	//
	// - on: Enabled.
	//
	// - off: Disabled.
	//
	// example:
	//
	// on
	Http2Origin *string `json:"Http2Origin,omitempty" xml:"Http2Origin,omitempty"`
	// The content of the rule, which uses a conditional expression to match user requests. You do not need to set this parameter when you add a global configuration. Two scenarios are supported:
	//
	// - Match all incoming requests: Set the value to true.
	//
	// - Match specified requests: Set the value to a custom expression, such as (http.host eq "video.example.com").
	//
	// example:
	//
	// (http.host eq \"video.example.com\")
	Rule *string `json:"Rule,omitempty" xml:"Rule,omitempty"`
	// Specifies whether to enable the rule. You do not need to set this parameter when you add a global configuration. Valid values:
	//
	// - on: Enabled.
	//
	// - off: Disabled.
	//
	// example:
	//
	// on
	RuleEnable *string `json:"RuleEnable,omitempty" xml:"RuleEnable,omitempty"`
	// The name of the rule. You do not need to set this parameter when you add a global configuration.
	//
	// > When you create a rule configuration, you must provide the RuleName, Rule, and RuleEnable parameters at the same time. When you create a global configuration, you do not need to provide these three parameters.
	//
	// example:
	//
	// rule_example
	RuleName *string `json:"RuleName,omitempty" xml:"RuleName,omitempty"`
	// The execution order of the rule. A smaller value indicates a higher priority.
	//
	// example:
	//
	// 1
	Sequence *int32 `json:"Sequence,omitempty" xml:"Sequence,omitempty"`
	// The ID of the site. You can call the [ListSites](~~ListSites~~) operation to query the site ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 340035003106221
	SiteId *int64 `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
	// The version number of the site configuration. For sites with configuration version management enabled, you can use this parameter to specify the site version for which the configuration takes effect. Default value: 0.
	//
	// example:
	//
	// 1
	SiteVersion *int32 `json:"SiteVersion,omitempty" xml:"SiteVersion,omitempty"`
	// Specifies whether to enable the smart routing service. Default value: off. Valid values:
	//
	// - on: Enabled.
	//
	// - off: Disabled.
	//
	// example:
	//
	// on
	SmartRouting *string `json:"SmartRouting,omitempty" xml:"SmartRouting,omitempty"`
	// The maximum size of an uploaded file. Unit: MB. Valid values: 100 to 500.
	//
	// example:
	//
	// 100
	UploadMaxFilesize *string `json:"UploadMaxFilesize,omitempty" xml:"UploadMaxFilesize,omitempty"`
	// Specifies whether to enable WebSocket. Default value: on. Valid values:
	//
	// - on: Enabled.
	//
	// - off: Disabled.
	//
	// example:
	//
	// on
	Websocket *string `json:"Websocket,omitempty" xml:"Websocket,omitempty"`
}

func (s CreateNetworkOptimizationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNetworkOptimizationRequest) GoString() string {
	return s.String()
}

func (s *CreateNetworkOptimizationRequest) GetGrpc() *string {
	return s.Grpc
}

func (s *CreateNetworkOptimizationRequest) GetHttp2Origin() *string {
	return s.Http2Origin
}

func (s *CreateNetworkOptimizationRequest) GetRule() *string {
	return s.Rule
}

func (s *CreateNetworkOptimizationRequest) GetRuleEnable() *string {
	return s.RuleEnable
}

func (s *CreateNetworkOptimizationRequest) GetRuleName() *string {
	return s.RuleName
}

func (s *CreateNetworkOptimizationRequest) GetSequence() *int32 {
	return s.Sequence
}

func (s *CreateNetworkOptimizationRequest) GetSiteId() *int64 {
	return s.SiteId
}

func (s *CreateNetworkOptimizationRequest) GetSiteVersion() *int32 {
	return s.SiteVersion
}

func (s *CreateNetworkOptimizationRequest) GetSmartRouting() *string {
	return s.SmartRouting
}

func (s *CreateNetworkOptimizationRequest) GetUploadMaxFilesize() *string {
	return s.UploadMaxFilesize
}

func (s *CreateNetworkOptimizationRequest) GetWebsocket() *string {
	return s.Websocket
}

func (s *CreateNetworkOptimizationRequest) SetGrpc(v string) *CreateNetworkOptimizationRequest {
	s.Grpc = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetHttp2Origin(v string) *CreateNetworkOptimizationRequest {
	s.Http2Origin = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetRule(v string) *CreateNetworkOptimizationRequest {
	s.Rule = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetRuleEnable(v string) *CreateNetworkOptimizationRequest {
	s.RuleEnable = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetRuleName(v string) *CreateNetworkOptimizationRequest {
	s.RuleName = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetSequence(v int32) *CreateNetworkOptimizationRequest {
	s.Sequence = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetSiteId(v int64) *CreateNetworkOptimizationRequest {
	s.SiteId = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetSiteVersion(v int32) *CreateNetworkOptimizationRequest {
	s.SiteVersion = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetSmartRouting(v string) *CreateNetworkOptimizationRequest {
	s.SmartRouting = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetUploadMaxFilesize(v string) *CreateNetworkOptimizationRequest {
	s.UploadMaxFilesize = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) SetWebsocket(v string) *CreateNetworkOptimizationRequest {
	s.Websocket = &v
	return s
}

func (s *CreateNetworkOptimizationRequest) Validate() error {
	return dara.Validate(s)
}
