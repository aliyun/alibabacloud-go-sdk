// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListClientAlertModeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMode(v string) *ListClientAlertModeRequest
	GetMode() *string
	SetResourceDirectoryAccountId(v int64) *ListClientAlertModeRequest
	GetResourceDirectoryAccountId() *int64
}

type ListClientAlertModeRequest struct {
	// Specifies the protection mode. Valid values:
	//
	// - **strict**: Strict mode. Defense mode has a certain risk of false positives and is recommended for use during critical event protection.
	//
	// - **balance**: Balance mode. Defense mode detects more suspicious risks while reducing false positives.
	//
	// example:
	//
	// strict
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListClientAlertModeRequest) String() string {
	return dara.Prettify(s)
}

func (s ListClientAlertModeRequest) GoString() string {
	return s.String()
}

func (s *ListClientAlertModeRequest) GetMode() *string {
	return s.Mode
}

func (s *ListClientAlertModeRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListClientAlertModeRequest) SetMode(v string) *ListClientAlertModeRequest {
	s.Mode = &v
	return s
}

func (s *ListClientAlertModeRequest) SetResourceDirectoryAccountId(v int64) *ListClientAlertModeRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListClientAlertModeRequest) Validate() error {
	return dara.Validate(s)
}
