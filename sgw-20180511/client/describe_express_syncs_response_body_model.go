// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeExpressSyncsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeExpressSyncsResponseBody
	GetCode() *string
	SetExpressSyncs(v *DescribeExpressSyncsResponseBodyExpressSyncs) *DescribeExpressSyncsResponseBody
	GetExpressSyncs() *DescribeExpressSyncsResponseBodyExpressSyncs
	SetMessage(v string) *DescribeExpressSyncsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeExpressSyncsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeExpressSyncsResponseBody
	GetSuccess() *bool
}

type DescribeExpressSyncsResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code         *string                                       `json:"Code,omitempty" xml:"Code,omitempty"`
	ExpressSyncs *DescribeExpressSyncsResponseBodyExpressSyncs `json:"ExpressSyncs,omitempty" xml:"ExpressSyncs,omitempty" type:"Struct"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 50DE1383-D4A1-433C-98A6-459C1830A888
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The request result. Valid values:
	//
	//  - true: Yes.
	//
	//  - false: No.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeExpressSyncsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeExpressSyncsResponseBody) GetExpressSyncs() *DescribeExpressSyncsResponseBodyExpressSyncs {
	return s.ExpressSyncs
}

func (s *DescribeExpressSyncsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeExpressSyncsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeExpressSyncsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeExpressSyncsResponseBody) SetCode(v string) *DescribeExpressSyncsResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeExpressSyncsResponseBody) SetExpressSyncs(v *DescribeExpressSyncsResponseBodyExpressSyncs) *DescribeExpressSyncsResponseBody {
	s.ExpressSyncs = v
	return s
}

func (s *DescribeExpressSyncsResponseBody) SetMessage(v string) *DescribeExpressSyncsResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeExpressSyncsResponseBody) SetRequestId(v string) *DescribeExpressSyncsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeExpressSyncsResponseBody) SetSuccess(v bool) *DescribeExpressSyncsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeExpressSyncsResponseBody) Validate() error {
	if s.ExpressSyncs != nil {
		if err := s.ExpressSyncs.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeExpressSyncsResponseBodyExpressSyncs struct {
	ExpressSync []*DescribeExpressSyncsResponseBodyExpressSyncsExpressSync `json:"ExpressSync,omitempty" xml:"ExpressSync,omitempty" type:"Repeated"`
}

func (s DescribeExpressSyncsResponseBodyExpressSyncs) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncsResponseBodyExpressSyncs) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncs) GetExpressSync() []*DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	return s.ExpressSync
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncs) SetExpressSync(v []*DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) *DescribeExpressSyncsResponseBodyExpressSyncs {
	s.ExpressSync = v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncs) Validate() error {
	if s.ExpressSync != nil {
		for _, item := range s.ExpressSync {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeExpressSyncsResponseBodyExpressSyncsExpressSync struct {
	BucketName    *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	BucketPrefix  *string `json:"BucketPrefix,omitempty" xml:"BucketPrefix,omitempty"`
	BucketRegion  *string `json:"BucketRegion,omitempty" xml:"BucketRegion,omitempty"`
	Description   *string `json:"Description,omitempty" xml:"Description,omitempty"`
	ExpressSyncId *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	MnsTopic      *string `json:"MnsTopic,omitempty" xml:"MnsTopic,omitempty"`
	Name          *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) String() string {
	return dara.Prettify(s)
}

func (s DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GoString() string {
	return s.String()
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetBucketName() *string {
	return s.BucketName
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetBucketPrefix() *string {
	return s.BucketPrefix
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetBucketRegion() *string {
	return s.BucketRegion
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetDescription() *string {
	return s.Description
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetMnsTopic() *string {
	return s.MnsTopic
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) GetName() *string {
	return s.Name
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetBucketName(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.BucketName = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetBucketPrefix(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.BucketPrefix = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetBucketRegion(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.BucketRegion = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetDescription(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.Description = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetExpressSyncId(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.ExpressSyncId = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetMnsTopic(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.MnsTopic = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) SetName(v string) *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync {
	s.Name = &v
	return s
}

func (s *DescribeExpressSyncsResponseBodyExpressSyncsExpressSync) Validate() error {
	return dara.Validate(s)
}
