// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetKnowledgeBaseConfigurationResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetChangeRecordEnabled(v bool) *GetKnowledgeBaseConfigurationResponseBody
	GetChangeRecordEnabled() *bool
	SetCode(v string) *GetKnowledgeBaseConfigurationResponseBody
	GetCode() *string
	SetDirectoryId(v string) *GetKnowledgeBaseConfigurationResponseBody
	GetDirectoryId() *string
	SetMessage(v string) *GetKnowledgeBaseConfigurationResponseBody
	GetMessage() *string
	SetOoVisibilityMode(v string) *GetKnowledgeBaseConfigurationResponseBody
	GetOoVisibilityMode() *string
	SetOperatingObjectNames(v []*string) *GetKnowledgeBaseConfigurationResponseBody
	GetOperatingObjectNames() []*string
	SetRequestId(v string) *GetKnowledgeBaseConfigurationResponseBody
	GetRequestId() *string
}

type GetKnowledgeBaseConfigurationResponseBody struct {
	// Specifies whether to enable the AI version summary for subsequent content updates. If this parameter was not configured historically, false is returned.
	ChangeRecordEnabled *bool `json:"changeRecordEnabled,omitempty" xml:"changeRecordEnabled,omitempty"`
	// The business status code. A value of 200 indicates success. If the call fails, a specific business error code is returned.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The business ID of the root directory for the enterprise knowledge base. Subsequent configuration operations use this ID.
	//
	// example:
	//
	// kb-example
	DirectoryId *string `json:"directoryId,omitempty" xml:"directoryId,omitempty"`
	// The response message. The value is success if the call is successful. If the call fails, this parameter describes the cause of the error.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The digital employee association mode. A value of ALL indicates that the knowledge base is visible to all digital employees. A value of SPECIFIED indicates that the knowledge base is associated based on an explicit list. If ALL was not explicitly configured historically, SPECIFIED is returned. You cannot infer the mode solely based on whether the list is empty.
	//
	// example:
	//
	// SPECIFIED
	OoVisibilityMode *string `json:"ooVisibilityMode,omitempty" xml:"ooVisibilityMode,omitempty"`
	// The internal names of the explicitly associated digital employees. The names are deduplicated and sorted. If the mode is ALL, an empty array is returned. If the mode is SPECIFIED, an empty array indicates that no employees are associated.
	OperatingObjectNames []*string `json:"operatingObjectNames,omitempty" xml:"operatingObjectNames,omitempty" type:"Repeated"`
	// The request tracking ID. You can use this ID to troubleshoot issues related to this call.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetKnowledgeBaseConfigurationResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetKnowledgeBaseConfigurationResponseBody) GoString() string {
	return s.String()
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetChangeRecordEnabled() *bool {
	return s.ChangeRecordEnabled
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetDirectoryId() *string {
	return s.DirectoryId
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetOoVisibilityMode() *string {
	return s.OoVisibilityMode
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetOperatingObjectNames() []*string {
	return s.OperatingObjectNames
}

func (s *GetKnowledgeBaseConfigurationResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetChangeRecordEnabled(v bool) *GetKnowledgeBaseConfigurationResponseBody {
	s.ChangeRecordEnabled = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetCode(v string) *GetKnowledgeBaseConfigurationResponseBody {
	s.Code = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetDirectoryId(v string) *GetKnowledgeBaseConfigurationResponseBody {
	s.DirectoryId = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetMessage(v string) *GetKnowledgeBaseConfigurationResponseBody {
	s.Message = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetOoVisibilityMode(v string) *GetKnowledgeBaseConfigurationResponseBody {
	s.OoVisibilityMode = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetOperatingObjectNames(v []*string) *GetKnowledgeBaseConfigurationResponseBody {
	s.OperatingObjectNames = v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) SetRequestId(v string) *GetKnowledgeBaseConfigurationResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetKnowledgeBaseConfigurationResponseBody) Validate() error {
	return dara.Validate(s)
}
