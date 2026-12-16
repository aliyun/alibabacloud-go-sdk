// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLangfuseInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateLangfuseInstanceResponseBodyData) *CreateLangfuseInstanceResponseBody
	GetData() *CreateLangfuseInstanceResponseBodyData
	SetRequestId(v string) *CreateLangfuseInstanceResponseBody
	GetRequestId() *string
}

type CreateLangfuseInstanceResponseBody struct {
	// The response data.
	//
	// example:
	//
	// {"DBInstanceId": "lfs-uf6i******"}
	Data *CreateLangfuseInstanceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// F5178C10-1407-4987-9133-DE4DC9119F75
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateLangfuseInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceResponseBody) GetData() *CreateLangfuseInstanceResponseBodyData {
	return s.Data
}

func (s *CreateLangfuseInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateLangfuseInstanceResponseBody) SetData(v *CreateLangfuseInstanceResponseBodyData) *CreateLangfuseInstanceResponseBody {
	s.Data = v
	return s
}

func (s *CreateLangfuseInstanceResponseBody) SetRequestId(v string) *CreateLangfuseInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateLangfuseInstanceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateLangfuseInstanceResponseBodyData struct {
	// The cluster ID.
	//
	// example:
	//
	// cc-bp100p4q1g9z3****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
}

func (s CreateLangfuseInstanceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateLangfuseInstanceResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateLangfuseInstanceResponseBodyData) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *CreateLangfuseInstanceResponseBodyData) SetDBInstanceId(v string) *CreateLangfuseInstanceResponseBodyData {
	s.DBInstanceId = &v
	return s
}

func (s *CreateLangfuseInstanceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
