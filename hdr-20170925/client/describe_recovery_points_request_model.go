// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPointsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeRecoveryPointsRequest
	GetSecurityToken() *string
	SetServerId(v string) *DescribeRecoveryPointsRequest
	GetServerId() *string
	SetStartTime(v int64) *DescribeRecoveryPointsRequest
	GetStartTime() *int64
}

type DescribeRecoveryPointsRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the protected server.
	//
	// example:
	//
	// sr-0008fj9dbe1xzlg6805i
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The start time from which to query available recovery points.
	//
	// example:
	//
	// 1633503912
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s DescribeRecoveryPointsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPointsRequest) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPointsRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeRecoveryPointsRequest) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeRecoveryPointsRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeRecoveryPointsRequest) SetSecurityToken(v string) *DescribeRecoveryPointsRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeRecoveryPointsRequest) SetServerId(v string) *DescribeRecoveryPointsRequest {
	s.ServerId = &v
	return s
}

func (s *DescribeRecoveryPointsRequest) SetStartTime(v int64) *DescribeRecoveryPointsRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeRecoveryPointsRequest) Validate() error {
	return dara.Validate(s)
}
