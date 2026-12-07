// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchValidateVirtualMcpToolsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *BatchValidateVirtualMcpToolsRequestBody) *BatchValidateVirtualMcpToolsRequest
	GetBody() *BatchValidateVirtualMcpToolsRequestBody
}

type BatchValidateVirtualMcpToolsRequest struct {
	// The batch validation request.
	//
	// This parameter is required.
	Body *BatchValidateVirtualMcpToolsRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s BatchValidateVirtualMcpToolsRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsRequest) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsRequest) GetBody() *BatchValidateVirtualMcpToolsRequestBody {
	return s.Body
}

func (s *BatchValidateVirtualMcpToolsRequest) SetBody(v *BatchValidateVirtualMcpToolsRequestBody) *BatchValidateVirtualMcpToolsRequest {
	s.Body = v
	return s
}

func (s *BatchValidateVirtualMcpToolsRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchValidateVirtualMcpToolsRequestBody struct {
	// The saved virtual MCP IDs in the current workspace. You can specify 1 to 20 unique IDs. The server validates the IDs based on the saved tool selections, revision numbers, and digest baselines. A single batch can involve up to 10 different source MCPs, and up to 10 sources can be checked concurrently in each round.
	//
	// This parameter is required.
	McpIds []*string `json:"mcpIds,omitempty" xml:"mcpIds,omitempty" type:"Repeated"`
}

func (s BatchValidateVirtualMcpToolsRequestBody) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsRequestBody) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsRequestBody) GetMcpIds() []*string {
	return s.McpIds
}

func (s *BatchValidateVirtualMcpToolsRequestBody) SetMcpIds(v []*string) *BatchValidateVirtualMcpToolsRequestBody {
	s.McpIds = v
	return s
}

func (s *BatchValidateVirtualMcpToolsRequestBody) Validate() error {
	return dara.Validate(s)
}
