// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAIResourceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateAIResourceResponseBodyData) *CreateAIResourceResponseBody
	GetData() *CreateAIResourceResponseBodyData
	SetRequestId(v string) *CreateAIResourceResponseBody
	GetRequestId() *string
}

type CreateAIResourceResponseBody struct {
	// The returned data.
	Data *CreateAIResourceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 06758CAB-1204-5852-A471-29C87D5C1D0F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAIResourceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAIResourceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAIResourceResponseBody) GetData() *CreateAIResourceResponseBodyData {
	return s.Data
}

func (s *CreateAIResourceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAIResourceResponseBody) SetData(v *CreateAIResourceResponseBodyData) *CreateAIResourceResponseBody {
	s.Data = v
	return s
}

func (s *CreateAIResourceResponseBody) SetRequestId(v string) *CreateAIResourceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAIResourceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAIResourceResponseBodyData struct {
	// The instance ID.
	//
	// example:
	//
	// selectdb-cn-7213cjv****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
}

func (s CreateAIResourceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateAIResourceResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateAIResourceResponseBodyData) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateAIResourceResponseBodyData) SetDBInstanceId(v string) *CreateAIResourceResponseBodyData {
	s.DBInstanceId = &v
	return s
}

func (s *CreateAIResourceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
