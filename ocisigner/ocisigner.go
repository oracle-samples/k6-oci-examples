// Package ocisigner demonstrates a small k6 extension that exposes OCI request
// signing helpers to JavaScript.
package ocisigner

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	ocicommon "github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/common/auth"
	"go.k6.io/k6/js/modules"
)

const (
	defaultOpcRequestIDPrefix = "oci"
	maxOpcRequestIDPrefixLen  = 15
	opcRequestIDLen           = 32
	opcRequestIDAlphabet      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

type (
	// RootModule is the top-level module object that k6 registers once for the
	// whole process. It caches OCI configuration providers so VUs can reuse them
	// instead of recreating them for every request.
	RootModule struct {
		userPrincipalProvider     ocicommon.ConfigurationProvider
		instancePrincipalProvider ocicommon.ConfigurationProvider
		resourcePrincipalProvider ocicommon.ConfigurationProvider
		mu                        sync.Mutex
	}

	// ModuleInstance is created once per VU. This is the right place for per-VU
	// state, such as the random source used to generate request IDs.
	ModuleInstance struct {
		root *RootModule
		rng  *rand.Rand
	}

	// Request is the minimal input the JavaScript side needs to provide so the
	// OCI SDK can sign a regular net/http request.
	//
	// Security note: this sample assumes the JavaScript caller has already
	// validated the URL, method, and body contents before invoking the signer.
	Request struct {
		URL    string `json:"url"`
		Method string `json:"method"`
		Body   string `json:"body,omitempty"`
	}
)

var (
	_ modules.Module   = &RootModule{}
	_ modules.Instance = &ModuleInstance{}
)

func init() {
	// This makes the extension importable from JavaScript as:
	//   import ocisigner from "k6/x/ocisigner";
	modules.Register("k6/x/ocisigner", new(RootModule))
}

func (rm *RootModule) NewModuleInstance(modules.VU) modules.Instance {
	// k6 calls this once per VU, so each VU gets its own instance while still
	// sharing the root module's cached OCI providers.
	return &ModuleInstance{
		root: rm,
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (mi *ModuleInstance) Exports() modules.Exports {
	// Anything exposed here becomes callable from JavaScript through the module's
	// default export object.
	return modules.Exports{
		Default: map[string]interface{}{
			"generateClientOpcRequestId":   mi.generateClientOpcRequestID,
			"userPrincipalSignHeaders":     mi.UserPrincipalSignHeaders,
			"instancePrincipalSignHeaders": mi.InstancePrincipalSignHeaders,
			"resourcePrincipalSignHeaders": mi.ResourcePrincipalSignHeaders,
		},
	}
}

func (mi *ModuleInstance) generateClientOpcRequestID(args ...string) string {
	// opc-request-id is application-defined. This helper keeps the format simple:
	// a short prefix plus enough random characters to stay at a fixed length.
	prefix := defaultOpcRequestIDPrefix
	if len(args) > 0 && args[0] != "" {
		prefix = args[0]
	}

	if len(prefix) > maxOpcRequestIDPrefixLen {
		prefix = prefix[:maxOpcRequestIDPrefixLen]
	}

	randomLen := opcRequestIDLen - len(prefix) - 1
	var builder strings.Builder
	builder.Grow(opcRequestIDLen)
	builder.WriteString(prefix)
	builder.WriteByte('-')

	for i := 0; i < randomLen; i++ {
		builder.WriteByte(opcRequestIDAlphabet[mi.rng.Intn(len(opcRequestIDAlphabet))])
	}

	return builder.String()
}

func (mi *ModuleInstance) UserPrincipalSignHeaders(requestModel Request) (map[string]string, error) {
	// User principal uses the local OCI config file, typically ~/.oci/config.
	provider, err := mi.root.getUserPrincipalProvider()
	if err != nil {
		return nil, err
	}

	return signHeaders(provider, requestModel)
}

func (mi *ModuleInstance) InstancePrincipalSignHeaders(requestModel Request) (map[string]string, error) {
	// Instance principal is resolved from the OCI compute runtime environment.
	provider, err := mi.root.getInstancePrincipalProvider()
	if err != nil {
		return nil, err
	}

	return signHeaders(provider, requestModel)
}

func (mi *ModuleInstance) ResourcePrincipalSignHeaders(requestModel Request) (map[string]string, error) {
	// Resource principal is resolved from the OCI runtime environment of the
	// calling resource, such as a function or other supported service.
	provider, err := mi.root.getResourcePrincipalProvider()
	if err != nil {
		return nil, err
	}

	return signHeaders(provider, requestModel)
}

func signHeaders(provider ocicommon.ConfigurationProvider, requestModel Request) (map[string]string, error) {
	// The OCI SDK signs a normal net/http request. This helper builds one,
	// delegates signing to the SDK, then converts the resulting headers back
	// into a plain string map that is convenient to return to JavaScript.
	request, err := newSignedRequest(requestModel)
	if err != nil {
		return nil, err
	}

	if err := ocicommon.DefaultRequestSigner(provider).Sign(request); err != nil {
		return nil, fmt.Errorf("sign request: %w", err)
	}

	headers := make(map[string]string, len(request.Header))
	for name := range request.Header {
		headers[name] = request.Header.Get(name)
	}

	return headers, nil
}

func newSignedRequest(requestModel Request) (*http.Request, error) {
	// Build the exact request shape that will be signed. The signature depends on
	// method, URL, date, and sometimes body-related headers, so these values must
	// match the request the k6 script will actually send.
	//
	// Security note: this sample keeps the boundary compact and assumes the
	// caller has already validated requestModel before passing it into Go.
	method := strings.ToUpper(strings.TrimSpace(requestModel.Method))
	if method == "" {
		return nil, fmt.Errorf("method is required")
	}

	if requestModel.URL == "" {
		return nil, fmt.Errorf("url is required")
	}

	var bodyReader io.Reader
	if requestModel.Body != "" {
		bodyReader = bytes.NewReader([]byte(requestModel.Body))
	}

	request, err := http.NewRequest(method, requestModel.URL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// OCI signing requires a Date header, and JSON requests typically include a
	// Content-Type that should be present before signing.
	request.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	if requestModel.Body != "" {
		request.Header.Set("Content-Type", "application/json")
	}

	return request, nil
}

func (rm *RootModule) getUserPrincipalProvider() (ocicommon.ConfigurationProvider, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.userPrincipalProvider == nil {
		// Lazily create the provider so the extension can be loaded even if this
		// auth mode is never used in the current test.
		rm.userPrincipalProvider = ocicommon.DefaultConfigProvider()
	}

	return rm.userPrincipalProvider, nil
}

func (rm *RootModule) getInstancePrincipalProvider() (ocicommon.ConfigurationProvider, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.instancePrincipalProvider == nil {
		// Instance principal setup can contact OCI metadata services, so it is
		// better to do this only when the caller actually requests it.
		provider, err := auth.InstancePrincipalConfigurationProvider()
		if err != nil {
			return nil, fmt.Errorf("create instance principal provider: %w", err)
		}
		rm.instancePrincipalProvider = provider
	}

	return rm.instancePrincipalProvider, nil
}

func (rm *RootModule) getResourcePrincipalProvider() (ocicommon.ConfigurationProvider, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.resourcePrincipalProvider == nil {
		// Resource principal reads the runtime-specific environment needed to
		// exchange resource credentials for a signer.
		provider, err := auth.ResourcePrincipalConfigurationProvider()
		if err != nil {
			return nil, fmt.Errorf("create resource principal provider: %w", err)
		}
		rm.resourcePrincipalProvider = provider
	}

	return rm.resourcePrincipalProvider, nil
}
