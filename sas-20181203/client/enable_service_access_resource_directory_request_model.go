// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableServiceAccessResourceDirectoryRequest interface {
  dara.Model
  String() string
  GoString() string
  SetResourceDirectoryAccountId(v int64) *EnableServiceAccessResourceDirectoryRequest
  GetResourceDirectoryAccountId() *int64 
}

type EnableServiceAccessResourceDirectoryRequest struct {
  // The ID of the member account in the resource folder (Alibaba Cloud account).
  // 
  // >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
  // 
  // example:
  // 
  // 127608589417****
  ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s EnableServiceAccessResourceDirectoryRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableServiceAccessResourceDirectoryRequest) GoString() string {
  return s.String()
}

func (s *EnableServiceAccessResourceDirectoryRequest) GetResourceDirectoryAccountId() *int64  {
  return s.ResourceDirectoryAccountId
}

func (s *EnableServiceAccessResourceDirectoryRequest) SetResourceDirectoryAccountId(v int64) *EnableServiceAccessResourceDirectoryRequest {
  s.ResourceDirectoryAccountId = &v
  return s
}

func (s *EnableServiceAccessResourceDirectoryRequest) Validate() error {
  return dara.Validate(s)
}

