package investigate

import "regexp"

// This file holds the framework knowledge of the checker as data: nothing else
// in the package names a framework.

// A known constant or exception class counts only when the citing file takes it
// from one of these modules.
const (
	javaStatusModule   = "org.springframework.http"
	nestModule         = "@nestjs/common"
	pythonHTTPModule   = "http"
	javaStatusType     = "HttpStatus"
	pythonStatusType   = "HTTPStatus"
	pythonStatusMember = "status"
)

// pythonStatusModules provide the "status" object and its constants.
var pythonStatusModules = []string{"fastapi", "starlette", "fastapi.status", "starlette.status"}

// statusNames are the members of the status enumerations.
var statusNames = map[string]int{
	"CONTINUE": 100, "SWITCHING_PROTOCOLS": 101,
	"OK": 200, "CREATED": 201, "ACCEPTED": 202, "NO_CONTENT": 204, "PARTIAL_CONTENT": 206,
	"MOVED_PERMANENTLY": 301, "FOUND": 302, "SEE_OTHER": 303, "NOT_MODIFIED": 304,
	"TEMPORARY_REDIRECT": 307, "PERMANENT_REDIRECT": 308,
	"BAD_REQUEST": 400, "UNAUTHORIZED": 401, "PAYMENT_REQUIRED": 402, "FORBIDDEN": 403,
	"NOT_FOUND": 404, "METHOD_NOT_ALLOWED": 405, "NOT_ACCEPTABLE": 406, "REQUEST_TIMEOUT": 408,
	"CONFLICT": 409, "GONE": 410, "LENGTH_REQUIRED": 411, "PRECONDITION_FAILED": 412,
	"PAYLOAD_TOO_LARGE": 413, "UNSUPPORTED_MEDIA_TYPE": 415, "I_AM_A_TEAPOT": 418,
	"UNPROCESSABLE_ENTITY": 422, "LOCKED": 423, "TOO_MANY_REQUESTS": 429,
	"INTERNAL_SERVER_ERROR": 500, "NOT_IMPLEMENTED": 501, "BAD_GATEWAY": 502,
	"SERVICE_UNAVAILABLE": 503, "GATEWAY_TIMEOUT": 504,
}

// numberedConstant matches names such as HTTP_409_CONFLICT.
var numberedConstant = regexp.MustCompile(`^HTTP_([1-5][0-9][0-9])_[A-Z_]+$`)

// statusExceptions are library exception classes that fix their status.
var statusExceptions = map[string]int{
	"BadRequestException": 400, "UnauthorizedException": 401, "ForbiddenException": 403,
	"NotFoundException": 404, "NotAcceptableException": 406, "RequestTimeoutException": 408,
	"ConflictException": 409, "GoneException": 410, "PayloadTooLargeException": 413,
	"UnsupportedMediaTypeException": 415, "UnprocessableEntityException": 422,
	"InternalServerErrorException": 500, "NotImplementedException": 501,
	"BadGatewayException": 502, "ServiceUnavailableException": 503, "GatewayTimeoutException": 504,
}

// externalThrowables are library exceptions a step may name although the
// index does not hold them, with the module each comes from.
var externalThrowables = func() map[string][]string {
	out := map[string][]string{
		"ResponseStatusException": {"org.springframework.web.server"},
		"HttpException":           {nestModule},
		"HTTPException":           {"fastapi", "starlette.exceptions", "fastapi.exceptions"},
	}
	for name := range statusExceptions {
		out[name] = []string{nestModule}
	}
	return out
}()

// statusContexts are the calls, annotations and keys whose argument or value
// is a response status. A number or constant anywhere else states no status.
var statusContexts = map[string]bool{
	"status": true, "Status": true, "sendStatus": true, "status_code": true, "statusCode": true,
	"HttpCode": true, "ResponseStatus": true, "ResponseEntity": true, "ResponseStatusException": true,
	"HttpException": true, "HTTPException": true, "JSONResponse": true, "Response": true,
}

// responseType is the class whose factories and constructor build a response.
const responseType = "ResponseEntity"

// statusSetters take nothing but a status: any other argument is a status that
// cannot be read.
var statusSetters = map[string]bool{"status": true, "sendStatus": true, "status_code": true}

// handlerMarkers are the annotations and decorators of exception handlers.
var handlerMarkers = map[string]bool{"ExceptionHandler": true, "exception_handler": true, "Catch": true}

// scopedMarkers handle only their own class unless it carries a global marker.
var scopedMarkers = map[string]bool{"ExceptionHandler": true}

var globalMarkers = map[string]bool{"ControllerAdvice": true, "RestControllerAdvice": true}

// statusMarkers give a class or method a fixed status.
var statusMarkers = map[string]bool{"ResponseStatus": true, "HttpCode": true}

// validationMarkers ask for a parameter to be validated.
var validationMarkers = map[string]bool{"Valid": true, "Validated": true}

// catchAll are caught types that may hold any exception.
var catchAll = map[string]bool{
	"Throwable": true, "Exception": true, "RuntimeException": true, "Error": true, "BaseException": true,
}

// universal are caught or handled types that take every exception.
var universal = map[string]bool{"Throwable": true, "Exception": true, "BaseException": true}

// testSource matches files of tests, whose doubles and handlers do not run in
// the product.
var testSource = regexp.MustCompile(`(^|/)(test|tests|__tests__|e2e)/|\.(spec|test)\.[cm]?[jt]sx?$|(^|/)(test_[^/]*|[^/]*_test|conftest)\.py$|Tests?\.java$`)

// conditionStatuses are the statuses each named condition may state.
var conditionStatuses = map[string][]int{
	"invalid_input": {400, 422}, "unauthenticated": {401}, "forbidden": {403},
	"not_found": {404}, "conflict": {409},
}
