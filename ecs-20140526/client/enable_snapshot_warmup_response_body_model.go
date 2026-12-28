// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSnapshotWarmupResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableSnapshotWarmupResponseBody
  GetRequestId() *string 
}

type EnableSnapshotWarmupResponseBody struct {
  // The request ID.
  // 
  // example:
  // 
  // 473469C7-AA6F-4DC5-B3DB-A3DC0DE3****
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s EnableSnapshotWarmupResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableSnapshotWarmupResponseBody) GoString() string {
  return s.String()
}

func (s *EnableSnapshotWarmupResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableSnapshotWarmupResponseBody) SetRequestId(v string) *EnableSnapshotWarmupResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableSnapshotWarmupResponseBody) Validate() error {
  return dara.Validate(s)
}

