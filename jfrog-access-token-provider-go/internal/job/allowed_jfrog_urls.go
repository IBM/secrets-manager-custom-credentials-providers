package job

// AllowedJfrogURLs is the hardcoded list of allowed values for the SMIN_JFROG_BASE_URL
//
// SECURITY: A JFrog login token is sent to the configured JFrog base URL.
// SMIN_JFROG_BASE_URL is supplied by whoever creates the secret, so it must never be trusted as-is.
// It is only accepted if it matches one of the entries below.
//
// The allowed list below is currently empty. You must edit this list to include one or
// more JFrog base URLs that are valid in your configuration.

// ****** Example ******
//var AllowedJfrogURLs = []string{
//	"https://your_server_name.jfrog.io",
//	"https://server_name.your_company.com",
//	"https://server_name.your_company.com:8082",
//}

var AllowedJfrogURLs = []string{}
