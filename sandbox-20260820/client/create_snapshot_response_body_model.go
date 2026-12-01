// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSnapshotResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateSnapshotResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *CreateSnapshotResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateSnapshotResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateSnapshotResponseBody
	GetRequestId() *string
	SetSnapshot(v *E2BSnapshot) *CreateSnapshotResponseBody
	GetSnapshot() *E2BSnapshot
	SetSuccess(v bool) *CreateSnapshotResponseBody
	GetSuccess() *bool
}

type CreateSnapshotResponseBody struct {
	// The response code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message. The value is success if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// B5AD8B54-4358-5F5B-ACAA-52F2016459C6
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The information about the created snapshot.
	Snapshot *E2BSnapshot `json:"snapshot,omitempty" xml:"snapshot,omitempty"`
	// Indicates whether the request is successful. A value of false indicates that the request failed.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CreateSnapshotResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSnapshotResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSnapshotResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateSnapshotResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateSnapshotResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateSnapshotResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSnapshotResponseBody) GetSnapshot() *E2BSnapshot {
	return s.Snapshot
}

func (s *CreateSnapshotResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateSnapshotResponseBody) SetCode(v string) *CreateSnapshotResponseBody {
	s.Code = &v
	return s
}

func (s *CreateSnapshotResponseBody) SetHttpStatusCode(v int32) *CreateSnapshotResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateSnapshotResponseBody) SetMessage(v string) *CreateSnapshotResponseBody {
	s.Message = &v
	return s
}

func (s *CreateSnapshotResponseBody) SetRequestId(v string) *CreateSnapshotResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSnapshotResponseBody) SetSnapshot(v *E2BSnapshot) *CreateSnapshotResponseBody {
	s.Snapshot = v
	return s
}

func (s *CreateSnapshotResponseBody) SetSuccess(v bool) *CreateSnapshotResponseBody {
	s.Success = &v
	return s
}

func (s *CreateSnapshotResponseBody) Validate() error {
	if s.Snapshot != nil {
		if err := s.Snapshot.Validate(); err != nil {
			return err
		}
	}
	return nil
}
