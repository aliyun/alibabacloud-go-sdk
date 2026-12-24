// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iValidateEmailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAsyncOnRateLimit(v bool) *ValidateEmailRequest
	GetAsyncOnRateLimit() *bool
	SetCheckGraylist(v bool) *ValidateEmailRequest
	GetCheckGraylist() *bool
	SetEmail(v string) *ValidateEmailRequest
	GetEmail() *string
	SetProbeType(v string) *ValidateEmailRequest
	GetProbeType() *string
	SetTimeout(v int64) *ValidateEmailRequest
	GetTimeout() *int64
}

type ValidateEmailRequest struct {
	// example:
	//
	// false
	AsyncOnRateLimit *bool `json:"AsyncOnRateLimit,omitempty" xml:"AsyncOnRateLimit,omitempty"`
	// Specifies whether to check the graylist. Default value: false. The result is asynchronously notified through EventBridge.
	//
	// example:
	//
	// true
	CheckGraylist *bool `json:"CheckGraylist,omitempty" xml:"CheckGraylist,omitempty"`
	// The email address to be validated.
	//
	// This parameter is required.
	//
	// example:
	//
	// xxx@yyy.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// The check type. Valid values:
	//
	// - FULL: enables all check capabilities, including SMTP probing. Because SMTP probing involves remote connections, the overall latency is high. This value is suitable for scenarios that are not sensitive to response time. A single check consumes one address validation quota. In this mode, the UNKNOWN status is not metered.
	//
	// - BASIC_ONLY: enables all check capabilities except SMTP probing, with low latency. This value is suitable for scenarios that are sensitive to response time, such as real-time validation of email addresses during registration to check whether the address is a disposable email or an abnormal address such as an MX forwarding address, to defend against batch registration by the cyber underground economy chain. A single check consumes one-third of an address validation quota. In this mode, the UNKNOWN status is metered.
	//
	// example:
	//
	// FULL
	ProbeType *string `json:"ProbeType,omitempty" xml:"ProbeType,omitempty"`
	// The timeout period for the check, in seconds. If this parameter is not specified or is set to 0, the default value is 20 seconds in FULL mode and 3 seconds in BASIC_ONLY mode. If a value from 1 to 20 is specified, the specified value is used. If a value greater than 20 is specified, 20 seconds is used. This value specifies the maximum wait time for the check. The check returns immediately if it completes early. Overhead such as quota checks is not included in the timeout period.
	//
	// example:
	//
	// 20
	Timeout *int64 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s ValidateEmailRequest) String() string {
	return dara.Prettify(s)
}

func (s ValidateEmailRequest) GoString() string {
	return s.String()
}

func (s *ValidateEmailRequest) GetAsyncOnRateLimit() *bool {
	return s.AsyncOnRateLimit
}

func (s *ValidateEmailRequest) GetCheckGraylist() *bool {
	return s.CheckGraylist
}

func (s *ValidateEmailRequest) GetEmail() *string {
	return s.Email
}

func (s *ValidateEmailRequest) GetProbeType() *string {
	return s.ProbeType
}

func (s *ValidateEmailRequest) GetTimeout() *int64 {
	return s.Timeout
}

func (s *ValidateEmailRequest) SetAsyncOnRateLimit(v bool) *ValidateEmailRequest {
	s.AsyncOnRateLimit = &v
	return s
}

func (s *ValidateEmailRequest) SetCheckGraylist(v bool) *ValidateEmailRequest {
	s.CheckGraylist = &v
	return s
}

func (s *ValidateEmailRequest) SetEmail(v string) *ValidateEmailRequest {
	s.Email = &v
	return s
}

func (s *ValidateEmailRequest) SetProbeType(v string) *ValidateEmailRequest {
	s.ProbeType = &v
	return s
}

func (s *ValidateEmailRequest) SetTimeout(v int64) *ValidateEmailRequest {
	s.Timeout = &v
	return s
}

func (s *ValidateEmailRequest) Validate() error {
	return dara.Validate(s)
}
