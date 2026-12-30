// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePrivateAccessApplicationL7SwitchShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationId(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetApplicationId() *string
	SetDevTagMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetDevTagMarkStatus() *string
	SetDownloadAuditStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetDownloadAuditStatus() *string
	SetPortRanges(v []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetPortRanges() []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges
	SetSrcIpMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetSrcIpMarkStatus() *string
	SetStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetStatus() *string
	SetTimeoutSec(v int32) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetTimeoutSec() *int32
	SetUrlAccessMode(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetUrlAccessMode() *string
	SetUrlAccessPaths(v []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetUrlAccessPaths() []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths
	SetUrlAccessPathsV2Shrink(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetUrlAccessPathsV2Shrink() *string
	SetUserMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetUserMarkStatus() *string
	SetZeroTrustStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest
	GetZeroTrustStatus() *string
}

type UpdatePrivateAccessApplicationL7SwitchShrinkRequest struct {
	// The ID of the internal access application. Required.
	//
	// example:
	//
	// pa-application-e12860ef6c48****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The device tag marking switch. Required. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// example:
	//
	// Disabled
	DevTagMarkStatus *string `json:"DevTagMarkStatus,omitempty" xml:"DevTagMarkStatus,omitempty"`
	// The download audit switch for sensitive applications. Optional. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// example:
	//
	// Disabled
	DownloadAuditStatus *string `json:"DownloadAuditStatus,omitempty" xml:"DownloadAuditStatus,omitempty"`
	// The port ranges for the internal access application. Multiple port ranges must not be duplicated or overlap. You can specify up to 50 port ranges. This parameter takes effect and is verified only when Status is set to **Enabled**. If this parameter is not specified or an empty set is specified when Status is set to **Enabled**, the default ports 80, 443, 8080, and 465 are used. The effective ports are the intersection of the ports specified in this request and the configured port ranges of the internal access application.
	PortRanges []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges `json:"PortRanges,omitempty" xml:"PortRanges,omitempty" type:"Repeated"`
	// The source IP marking switch. Required. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// example:
	//
	// Disabled
	SrcIpMarkStatus *string `json:"SrcIpMarkStatus,omitempty" xml:"SrcIpMarkStatus,omitempty"`
	// The master switch for the Layer 7 access switch of the internal access application. Required. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// When this parameter is set to **Disabled**, PortRanges is neither verified nor saved.
	//
	// example:
	//
	// Enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The request timeout period in seconds. Valid values: 1 to 3600. Default value: 60. If this parameter is not specified or an invalid value is specified, the default value 60 is used.
	//
	// example:
	//
	// 60
	TimeoutSec *int32 `json:"TimeoutSec,omitempty" xml:"TimeoutSec,omitempty"`
	// The URL list type of the application, which takes effect for all rule groups. Allow indicates a whitelist, which allows only requests that match any rule group. Block indicates a blacklist, which blocks only requests that match any rule group. If no valid rules exist, access is not restricted. If this parameter is not specified, the original list type is retained. For the first configuration, the default value is Allow.
	//
	// example:
	//
	// Allow
	UrlAccessMode *string `json:"UrlAccessMode,omitempty" xml:"UrlAccessMode,omitempty"`
	// The URL access whitelist rules for the application. You can specify up to 20 rule groups. The size of the JSON-serialized string cannot exceed 2,048 bytes. This parameter takes effect only when Status is set to Enabled. A request passes the URL check only when both the path and the method match any rule group. Otherwise, the request is blocked. Requests that are already blocked by access policies are not allowed even if they pass the URL check. If this parameter is not specified or an empty array is specified, the original rules are cleared. The rules are also cleared when Status is set to Disabled.
	UrlAccessPaths []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths `json:"UrlAccessPaths,omitempty" xml:"UrlAccessPaths,omitempty" type:"Repeated"`
	// The list of URL access rule groups for the application, committed as a JSON array. You can specify up to 20 groups. This parameter takes effect only when application access hardening is enabled. A request matches a rule group only when both the request path and the request method meet the conditions of the same group. Do not specify this parameter and UrlAccessPaths at the same time. If you specify an empty array, omit both path parameters, or disable application access hardening, the original rules are cleared.
	UrlAccessPathsV2Shrink *string `json:"UrlAccessPathsV2,omitempty" xml:"UrlAccessPathsV2,omitempty"`
	// The user marking switch. Required. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// example:
	//
	// Enabled
	UserMarkStatus *string `json:"UserMarkStatus,omitempty" xml:"UserMarkStatus,omitempty"`
	// The host anti-bypass switch. Required. Valid values:
	//
	// - **Enabled**: Enabled.
	//
	// - **Disabled**: Disabled.
	//
	// example:
	//
	// Enabled
	ZeroTrustStatus *string `json:"ZeroTrustStatus,omitempty" xml:"ZeroTrustStatus,omitempty"`
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetDevTagMarkStatus() *string {
	return s.DevTagMarkStatus
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetDownloadAuditStatus() *string {
	return s.DownloadAuditStatus
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetPortRanges() []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges {
	return s.PortRanges
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetSrcIpMarkStatus() *string {
	return s.SrcIpMarkStatus
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetTimeoutSec() *int32 {
	return s.TimeoutSec
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetUrlAccessMode() *string {
	return s.UrlAccessMode
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetUrlAccessPaths() []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths {
	return s.UrlAccessPaths
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetUrlAccessPathsV2Shrink() *string {
	return s.UrlAccessPathsV2Shrink
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetUserMarkStatus() *string {
	return s.UserMarkStatus
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) GetZeroTrustStatus() *string {
	return s.ZeroTrustStatus
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetApplicationId(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.ApplicationId = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetDevTagMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.DevTagMarkStatus = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetDownloadAuditStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.DownloadAuditStatus = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetPortRanges(v []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.PortRanges = v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetSrcIpMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.SrcIpMarkStatus = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.Status = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetTimeoutSec(v int32) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.TimeoutSec = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetUrlAccessMode(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.UrlAccessMode = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetUrlAccessPaths(v []*UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.UrlAccessPaths = v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetUrlAccessPathsV2Shrink(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.UrlAccessPathsV2Shrink = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetUserMarkStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.UserMarkStatus = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) SetZeroTrustStatus(v string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequest {
	s.ZeroTrustStatus = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequest) Validate() error {
	if s.PortRanges != nil {
		for _, item := range s.PortRanges {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UrlAccessPaths != nil {
		for _, item := range s.UrlAccessPaths {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges struct {
	// The start port. The value must be less than or equal to the end port.
	//
	// example:
	//
	// 80
	Begin *int32 `json:"Begin,omitempty" xml:"Begin,omitempty"`
	// The end port. The value must be greater than or equal to the start port.
	//
	// example:
	//
	// 81
	End *int32 `json:"End,omitempty" xml:"End,omitempty"`
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) GetBegin() *int32 {
	return s.Begin
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) GetEnd() *int32 {
	return s.End
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) SetBegin(v int32) *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges {
	s.Begin = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) SetEnd(v int32) *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges {
	s.End = &v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestPortRanges) Validate() error {
	return dara.Validate(s)
}

type UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths struct {
	// The list of HTTP request methods allowed for the paths in this group. You can specify up to 7 methods. If this parameter is not specified or an empty array is specified, the request methods are not restricted.
	AllowMethods []*string `json:"AllowMethods,omitempty" xml:"AllowMethods,omitempty" type:"Repeated"`
	// The list of URL paths allowed for access in this group. You must specify at least 1 path and up to 20 paths. The paths match the path part of the request, excluding the protocol, domain name, and query parameters.
	Urls []*string `json:"Urls,omitempty" xml:"Urls,omitempty" type:"Repeated"`
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) GetAllowMethods() []*string {
	return s.AllowMethods
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) GetUrls() []*string {
	return s.Urls
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) SetAllowMethods(v []*string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths {
	s.AllowMethods = v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) SetUrls(v []*string) *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths {
	s.Urls = v
	return s
}

func (s *UpdatePrivateAccessApplicationL7SwitchShrinkRequestUrlAccessPaths) Validate() error {
	return dara.Validate(s)
}
