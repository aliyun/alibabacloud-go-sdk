// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRecoveryPointsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeRecoveryPointsResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeRecoveryPointsResponseBody
	GetMessage() *string
	SetRecoveryPoints(v *DescribeRecoveryPointsResponseBodyRecoveryPoints) *DescribeRecoveryPointsResponseBody
	GetRecoveryPoints() *DescribeRecoveryPointsResponseBodyRecoveryPoints
	SetRequestId(v string) *DescribeRecoveryPointsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeRecoveryPointsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeRecoveryPointsResponseBody
	GetTotalCount() *int32
}

type DescribeRecoveryPointsResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message        *string                                           `json:"Message,omitempty" xml:"Message,omitempty"`
	RecoveryPoints *DescribeRecoveryPointsResponseBodyRecoveryPoints `json:"RecoveryPoints,omitempty" xml:"RecoveryPoints,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 8260C928-1A54-545A-A3F2-51E6327D28E6
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of available recovery points.
	//
	// example:
	//
	// 15
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeRecoveryPointsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPointsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPointsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeRecoveryPointsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeRecoveryPointsResponseBody) GetRecoveryPoints() *DescribeRecoveryPointsResponseBodyRecoveryPoints {
	return s.RecoveryPoints
}

func (s *DescribeRecoveryPointsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeRecoveryPointsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeRecoveryPointsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeRecoveryPointsResponseBody) SetCode(v string) *DescribeRecoveryPointsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) SetMessage(v string) *DescribeRecoveryPointsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) SetRecoveryPoints(v *DescribeRecoveryPointsResponseBodyRecoveryPoints) *DescribeRecoveryPointsResponseBody {
	s.RecoveryPoints = v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) SetRequestId(v string) *DescribeRecoveryPointsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) SetSuccess(v bool) *DescribeRecoveryPointsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) SetTotalCount(v int32) *DescribeRecoveryPointsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBody) Validate() error {
	if s.RecoveryPoints != nil {
		if err := s.RecoveryPoints.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeRecoveryPointsResponseBodyRecoveryPoints struct {
	RecoveryPoint []*DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint `json:"recoveryPoint,omitempty" xml:"recoveryPoint,omitempty" type:"Repeated"`
}

func (s DescribeRecoveryPointsResponseBodyRecoveryPoints) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPointsResponseBodyRecoveryPoints) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPoints) GetRecoveryPoint() []*DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	return s.RecoveryPoint
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPoints) SetRecoveryPoint(v []*DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) *DescribeRecoveryPointsResponseBodyRecoveryPoints {
	s.RecoveryPoint = v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPoints) Validate() error {
	if s.RecoveryPoint != nil {
		for _, item := range s.RecoveryPoint {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint struct {
	ApplicationConsistent *bool   `json:"ApplicationConsistent,omitempty" xml:"ApplicationConsistent,omitempty"`
	DisableReason         *string `json:"DisableReason,omitempty" xml:"DisableReason,omitempty"`
	Disabled              *bool   `json:"Disabled,omitempty" xml:"Disabled,omitempty"`
	RecoveryPointId       *string `json:"RecoveryPointId,omitempty" xml:"RecoveryPointId,omitempty"`
	RecoveryPointTime     *int64  `json:"RecoveryPointTime,omitempty" xml:"RecoveryPointTime,omitempty"`
	Used                  *bool   `json:"Used,omitempty" xml:"Used,omitempty"`
}

func (s DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) String() string {
	return dara.Prettify(s)
}

func (s DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GoString() string {
	return s.String()
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetApplicationConsistent() *bool {
	return s.ApplicationConsistent
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetDisableReason() *string {
	return s.DisableReason
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetDisabled() *bool {
	return s.Disabled
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetRecoveryPointId() *string {
	return s.RecoveryPointId
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetRecoveryPointTime() *int64 {
	return s.RecoveryPointTime
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) GetUsed() *bool {
	return s.Used
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetApplicationConsistent(v bool) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.ApplicationConsistent = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetDisableReason(v string) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.DisableReason = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetDisabled(v bool) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.Disabled = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetRecoveryPointId(v string) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.RecoveryPointId = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetRecoveryPointTime(v int64) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.RecoveryPointTime = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) SetUsed(v bool) *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint {
	s.Used = &v
	return s
}

func (s *DescribeRecoveryPointsResponseBodyRecoveryPointsRecoveryPoint) Validate() error {
	return dara.Validate(s)
}
