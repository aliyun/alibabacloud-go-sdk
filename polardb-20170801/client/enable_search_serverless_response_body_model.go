// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSearchServerlessResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetRequestId(v string) *EnableSearchServerlessResponseBody
  GetRequestId() *string 
}

type EnableSearchServerlessResponseBody struct {
  // The unique identifier of the request. This identifier is used to locate the request and is not a background task ID.
  // 
  // example:
  // 
  // 5E71541A-6007-4DCC-A38A-F872C31FEB45
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s EnableSearchServerlessResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EnableSearchServerlessResponseBody) GoString() string {
  return s.String()
}

func (s *EnableSearchServerlessResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EnableSearchServerlessResponseBody) SetRequestId(v string) *EnableSearchServerlessResponseBody {
  s.RequestId = &v
  return s
}

func (s *EnableSearchServerlessResponseBody) Validate() error {
  return dara.Validate(s)
}

