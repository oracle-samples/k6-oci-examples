import http from "k6/http";
import { check } from "k6";
import ocisigner from "k6/x/ocisigner";

// Sample-code assumption: these values come from a trusted, pre-validated
// test harness. Before reusing this pattern in production, validate the target
// URL, allowed HTTP method, auth mode, and request body schema at the boundary.
const targetUrl = __ENV.TARGET_URL;
const targetMethod = (__ENV.TARGET_METHOD || "GET").toUpperCase();
const authMode = (__ENV.AUTH_MODE || "USER_PRINCIPAL").toUpperCase();
const requestBody = __ENV.REQUEST_BODY || "";

if (!targetUrl) {
  throw new Error("TARGET_URL is required");
}

function signHeaders(requestModel) {
  switch (authMode) {
    case "USER_PRINCIPAL":
      return ocisigner.userPrincipalSignHeaders(requestModel);
    case "INSTANCE_PRINCIPAL":
      return ocisigner.instancePrincipalSignHeaders(requestModel);
    case "RESOURCE_PRINCIPAL":
      return ocisigner.resourcePrincipalSignHeaders(requestModel);
    default:
      throw new Error(`unsupported AUTH_MODE: ${authMode}`);
  }
}

export function setup() {
  const requestModel = {
    url: targetUrl,
    method: targetMethod,
  };

  if (requestBody) {
    requestModel.body = requestBody;
  }

  return {
    requestModel,
    signedHeaders: signHeaders(requestModel),
  };
}

export default function (data) {
  const headers = { ...data.signedHeaders };
  headers["opc-request-id"] = ocisigner.generateClientOpcRequestId("k6-example");

  const response = http.request(
    data.requestModel.method,
    data.requestModel.url,
    data.requestModel.body || null,
    { headers }
  );

  check(response, {
    "status is 2xx or 3xx": (res) => res.status >= 200 && res.status < 400,
  });
}
