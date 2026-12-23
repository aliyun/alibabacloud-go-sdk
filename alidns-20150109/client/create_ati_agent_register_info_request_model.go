// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtiAgentRegisterInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentDescription(v string) *CreateAtiAgentRegisterInfoRequest
	GetAgentDescription() *string
	SetAgentDisplayName(v string) *CreateAtiAgentRegisterInfoRequest
	GetAgentDisplayName() *string
	SetAgentHost(v string) *CreateAtiAgentRegisterInfoRequest
	GetAgentHost() *string
	SetAgentSubHost(v string) *CreateAtiAgentRegisterInfoRequest
	GetAgentSubHost() *string
	SetAgentVersion(v string) *CreateAtiAgentRegisterInfoRequest
	GetAgentVersion() *string
	SetClientToken(v string) *CreateAtiAgentRegisterInfoRequest
	GetClientToken() *string
	SetDomainMode(v string) *CreateAtiAgentRegisterInfoRequest
	GetDomainMode() *string
	SetEndpoints(v []*CreateAtiAgentRegisterInfoRequestEndpoints) *CreateAtiAgentRegisterInfoRequest
	GetEndpoints() []*CreateAtiAgentRegisterInfoRequestEndpoints
	SetRegistrantId(v string) *CreateAtiAgentRegisterInfoRequest
	GetRegistrantId() *string
}

type CreateAtiAgentRegisterInfoRequest struct {
	// The description of the agent capabilities.
	//
	// example:
	//
	// Payment service
	AgentDescription *string `json:"AgentDescription,omitempty" xml:"AgentDescription,omitempty"`
	// The display name of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestAgent
	AgentDisplayName *string `json:"AgentDisplayName,omitempty" xml:"AgentDisplayName,omitempty"`
	// The domain name of the endpoint that the agent uses to provide external services.
	//
	// This parameter is required.
	//
	// example:
	//
	// example.com
	AgentHost *string `json:"AgentHost,omitempty" xml:"AgentHost,omitempty"`
	// The subdomain of the agent endpoint. This is required only in shared domain name mode and is used to uniquely identify the agent under the shared parent domain name.
	//
	// example:
	//
	// agent.example.com
	AgentSubHost *string `json:"AgentSubHost,omitempty" xml:"AgentSubHost,omitempty"`
	// The version of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1.0.1
	AgentVersion *string `json:"AgentVersion,omitempty" xml:"AgentVersion,omitempty"`
	// Ensures idempotency. The same value takes effect only once within 3 minutes.
	//
	// example:
	//
	// eyJhbGciOiJIUzI1NiIsInR5cC.....
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The domain name mode of the agent, which is used to determine the relationship between the access hostname and the identity hostname. In independent domain name mode, the two are the same. In shared domain name mode, an additional subdomain must be used as the identity hostname.
	//
	// example:
	//
	// INDEPENDENT
	DomainMode *string `json:"DomainMode,omitempty" xml:"DomainMode,omitempty"`
	// The endpoint information of the agent.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"AgentUrl":"https://www.example.com/mcp","Protocol":"A2A","Transports":["STREAMABLE-HTTP"]}]
	Endpoints []*CreateAtiAgentRegisterInfoRequestEndpoints `json:"Endpoints,omitempty" xml:"Endpoints,omitempty" type:"Repeated"`
	// The ID of the real-name verified registrant. Obtain this ID by calling the real-name verification API operation or from the ATS console.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2072277378616354816
	RegistrantId *string `json:"RegistrantId,omitempty" xml:"RegistrantId,omitempty"`
}

func (s CreateAtiAgentRegisterInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAtiAgentRegisterInfoRequest) GoString() string {
	return s.String()
}

func (s *CreateAtiAgentRegisterInfoRequest) GetAgentDescription() *string {
	return s.AgentDescription
}

func (s *CreateAtiAgentRegisterInfoRequest) GetAgentDisplayName() *string {
	return s.AgentDisplayName
}

func (s *CreateAtiAgentRegisterInfoRequest) GetAgentHost() *string {
	return s.AgentHost
}

func (s *CreateAtiAgentRegisterInfoRequest) GetAgentSubHost() *string {
	return s.AgentSubHost
}

func (s *CreateAtiAgentRegisterInfoRequest) GetAgentVersion() *string {
	return s.AgentVersion
}

func (s *CreateAtiAgentRegisterInfoRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateAtiAgentRegisterInfoRequest) GetDomainMode() *string {
	return s.DomainMode
}

func (s *CreateAtiAgentRegisterInfoRequest) GetEndpoints() []*CreateAtiAgentRegisterInfoRequestEndpoints {
	return s.Endpoints
}

func (s *CreateAtiAgentRegisterInfoRequest) GetRegistrantId() *string {
	return s.RegistrantId
}

func (s *CreateAtiAgentRegisterInfoRequest) SetAgentDescription(v string) *CreateAtiAgentRegisterInfoRequest {
	s.AgentDescription = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetAgentDisplayName(v string) *CreateAtiAgentRegisterInfoRequest {
	s.AgentDisplayName = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetAgentHost(v string) *CreateAtiAgentRegisterInfoRequest {
	s.AgentHost = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetAgentSubHost(v string) *CreateAtiAgentRegisterInfoRequest {
	s.AgentSubHost = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetAgentVersion(v string) *CreateAtiAgentRegisterInfoRequest {
	s.AgentVersion = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetClientToken(v string) *CreateAtiAgentRegisterInfoRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetDomainMode(v string) *CreateAtiAgentRegisterInfoRequest {
	s.DomainMode = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetEndpoints(v []*CreateAtiAgentRegisterInfoRequestEndpoints) *CreateAtiAgentRegisterInfoRequest {
	s.Endpoints = v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) SetRegistrantId(v string) *CreateAtiAgentRegisterInfoRequest {
	s.RegistrantId = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequest) Validate() error {
	if s.Endpoints != nil {
		for _, item := range s.Endpoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAtiAgentRegisterInfoRequestEndpoints struct {
	// The actual service address of the agent endpoint, which is the HTTPS entry point for the online agent. This field is required and can be up to 500 characters in length.
	//
	// - Example: https://my-agent.example.com/mcp
	//
	// Purpose: After a caller discovers the agent through DNS, the caller can use this URL to initiate a connection directly. This is the actual online address of the agent.
	//
	// example:
	//
	// https://www.example.com/mcp
	AgentUrl *string `json:"AgentUrl,omitempty" xml:"AgentUrl,omitempty"`
	// An optional URL that points to the metadata description file of the agent, which is typically in JSON format. Purpose: This URL allows other agents or clients to automatically discover the capability descriptions of the agent before connecting, including:
	//
	// - Features supported by the agent
	//
	// - Input/output formats
	//
	// - Version information
	//
	// - Other capability declarations
	//
	// example:
	//
	// // https://my-agent.example.com/.well-known/agent.json
	//
	// {
	//
	//   "name": "Smart Customer Service Assistant",
	//
	//   "version": "1.2.0",
	//
	//   "protocol": "MCP",
	//
	//   "description": "An intelligent customer service agent that provides product consultation, order inquiry, and after-sales services.",
	//
	//   "capabilities": {
	//
	//     "tools": [
	//
	//       { "name": "order_query", "description": "Query order status" },
	//
	//       { "name": "product_search", "description": "Search product information" },
	//
	//       { "name": "refund_request", "description": "Initiate a refund request" }
	//
	//     ],
	//
	//     "resources": [
	//
	//       { "uri": "faq://knowledge-base", "description": "FAQ knowledge base" }
	//
	//     ]
	//
	//   },
	//
	//   "endpoint": {
	//
	//     "url": "https://my-agent.example.com/mcp",
	//
	//     "transport": ["STREAMABLE-HTTP", "SSE"]
	//
	//   },
	//
	//   "policy": {
	//
	//     "authentication": "mTLS",
	//
	//     "rateLimit": "100/min"
	//
	//   }
	//
	// }
	MetadataUrl *string `json:"MetadataUrl,omitempty" xml:"MetadataUrl,omitempty"`
	// Specifies the communication protocol standard that the agent endpoint follows, which determines how callers interact with the agent:
	//
	// Protocol | Description
	//
	// - MCP: Model Context Protocol, an agent tool calling protocol introduced by Anthropic.
	//
	// - A2A: Agent-to-Agent Protocol, a cross-agent communication protocol introduced by Google.
	//
	// - OpenAPI: Standard RESTful API specification (Swagger/OpenAPI).
	//
	// Purpose: Other agents or clients use this protocol identifier to determine how to communicate with the agent. For example, the MCP protocol uses the MCP SDK, A2A uses the A2A SDK, and OpenAPI uses standard HTTP requests.
	//
	// example:
	//
	// A2A
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The transport method.
	//
	// example:
	//
	// ["STREAMABLE-HTTP"]
	Transports []*string `json:"Transports,omitempty" xml:"Transports,omitempty" type:"Repeated"`
}

func (s CreateAtiAgentRegisterInfoRequestEndpoints) String() string {
	return dara.Prettify(s)
}

func (s CreateAtiAgentRegisterInfoRequestEndpoints) GoString() string {
	return s.String()
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) GetAgentUrl() *string {
	return s.AgentUrl
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) GetMetadataUrl() *string {
	return s.MetadataUrl
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) GetProtocol() *string {
	return s.Protocol
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) GetTransports() []*string {
	return s.Transports
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) SetAgentUrl(v string) *CreateAtiAgentRegisterInfoRequestEndpoints {
	s.AgentUrl = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) SetMetadataUrl(v string) *CreateAtiAgentRegisterInfoRequestEndpoints {
	s.MetadataUrl = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) SetProtocol(v string) *CreateAtiAgentRegisterInfoRequestEndpoints {
	s.Protocol = &v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) SetTransports(v []*string) *CreateAtiAgentRegisterInfoRequestEndpoints {
	s.Transports = v
	return s
}

func (s *CreateAtiAgentRegisterInfoRequestEndpoints) Validate() error {
	return dara.Validate(s)
}
