// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeEndUserApplyCoordinateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopApplyCoordinateModels(v []*DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) *DescribeEndUserApplyCoordinateResponseBody
	GetDesktopApplyCoordinateModels() []*DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels
	SetDesktopGroupApplyCoordinateModels(v []*DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) *DescribeEndUserApplyCoordinateResponseBody
	GetDesktopGroupApplyCoordinateModels() []*DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels
	SetRequestId(v string) *DescribeEndUserApplyCoordinateResponseBody
	GetRequestId() *string
}

type DescribeEndUserApplyCoordinateResponseBody struct {
	// The list of remote assistance requests from desktop users.
	DesktopApplyCoordinateModels []*DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels `json:"DesktopApplyCoordinateModels,omitempty" xml:"DesktopApplyCoordinateModels,omitempty" type:"Repeated"`
	// The list of remote assistance requests from desktop group users.
	DesktopGroupApplyCoordinateModels []*DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels `json:"DesktopGroupApplyCoordinateModels,omitempty" xml:"DesktopGroupApplyCoordinateModels,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 062B1439-709A-580E-85DF-CE97A1560565
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeEndUserApplyCoordinateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeEndUserApplyCoordinateResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeEndUserApplyCoordinateResponseBody) GetDesktopApplyCoordinateModels() []*DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels {
	return s.DesktopApplyCoordinateModels
}

func (s *DescribeEndUserApplyCoordinateResponseBody) GetDesktopGroupApplyCoordinateModels() []*DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels {
	return s.DesktopGroupApplyCoordinateModels
}

func (s *DescribeEndUserApplyCoordinateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeEndUserApplyCoordinateResponseBody) SetDesktopApplyCoordinateModels(v []*DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) *DescribeEndUserApplyCoordinateResponseBody {
	s.DesktopApplyCoordinateModels = v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBody) SetDesktopGroupApplyCoordinateModels(v []*DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) *DescribeEndUserApplyCoordinateResponseBody {
	s.DesktopGroupApplyCoordinateModels = v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBody) SetRequestId(v string) *DescribeEndUserApplyCoordinateResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBody) Validate() error {
	if s.DesktopApplyCoordinateModels != nil {
		for _, item := range s.DesktopApplyCoordinateModels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.DesktopGroupApplyCoordinateModels != nil {
		for _, item := range s.DesktopGroupApplyCoordinateModels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels struct {
	// The time when the desktop user requested administrator assistance.
	//
	// example:
	//
	// 1678794261000
	ApplyCoordinateTime *int64 `json:"ApplyCoordinateTime,omitempty" xml:"ApplyCoordinateTime,omitempty"`
	// The ID of the cloud desktop.
	//
	// example:
	//
	// ecd-0q4zkk8c4fn2ivvu9
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The ID of the end user.
	//
	// example:
	//
	// Alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
}

func (s DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) String() string {
	return dara.Prettify(s)
}

func (s DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) GoString() string {
	return s.String()
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) GetApplyCoordinateTime() *int64 {
	return s.ApplyCoordinateTime
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) GetDesktopId() *string {
	return s.DesktopId
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) SetApplyCoordinateTime(v int64) *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels {
	s.ApplyCoordinateTime = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) SetDesktopId(v string) *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels {
	s.DesktopId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) SetEndUserId(v string) *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels {
	s.EndUserId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopApplyCoordinateModels) Validate() error {
	return dara.Validate(s)
}

type DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels struct {
	// The time when the desktop group user requested administrator assistance.
	//
	// example:
	//
	// 1678794261000
	ApplyCoordinateTime *int64 `json:"ApplyCoordinateTime,omitempty" xml:"ApplyCoordinateTime,omitempty"`
	// The ID of the cloud desktop.
	//
	// example:
	//
	// ecd-4gb23xig4bg5smuyd
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	// The ID of the end user.
	//
	// example:
	//
	// Alice
	EndUserId *string `json:"EndUserId,omitempty" xml:"EndUserId,omitempty"`
}

func (s DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) String() string {
	return dara.Prettify(s)
}

func (s DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) GoString() string {
	return s.String()
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) GetApplyCoordinateTime() *int64 {
	return s.ApplyCoordinateTime
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) GetDesktopId() *string {
	return s.DesktopId
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) GetEndUserId() *string {
	return s.EndUserId
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) SetApplyCoordinateTime(v int64) *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels {
	s.ApplyCoordinateTime = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) SetDesktopId(v string) *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels {
	s.DesktopId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) SetEndUserId(v string) *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels {
	s.EndUserId = &v
	return s
}

func (s *DescribeEndUserApplyCoordinateResponseBodyDesktopGroupApplyCoordinateModels) Validate() error {
	return dara.Validate(s)
}
