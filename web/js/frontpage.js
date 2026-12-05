// Front page start-up. This used to be an inline <script> block; the
// Content-Security-Policy only allows script files.
// Initialize variables for global reference
var link_mode = false;
var results;
var functions;
var plex_identity = "";
var client_key = "";
var plex_public_url = "";
var wrapperr_configured = false;
var api_url = window.location.origin + "/api/";
var application_name = "Wrapperr";
var application_name = "Error";

var url = "";
var code = 0;
var id = 0;

document.onreadystatechange = function() {

    switch (document.readyState) {
        case "loading":
            break;

        case "interactive":
            break;

        case "complete":
            // Get parameters from URL string
            var url_string = window.location.href
            var url = new URL(url_string);
            var hash = url.searchParams.get("hash");
            var close_me = url.searchParams.get("close_me");
            var viewWrappedAsUser = url.searchParams.get("viewWrappedAsUser");

            // Attempt to close the tab if instructed to
            if(close_me !== null) {
                window.close();
                return;
            }

            // If viewWrappedAsUser parameter is present, load wrapped data from sessionStorage
            if(viewWrappedAsUser !== null) {
                try {
                    var wrappedData = sessionStorage.getItem(viewWrappedAsUser);
                    if(wrappedData) {
                        var parsedData = JSON.parse(wrappedData);
                        // Clean up the sessionStorage entry
                        sessionStorage.removeItem(viewWrappedAsUser);
                        // Load the wrapped page directly
                        document.getElementById('loading').style.display = "none";
                        document.getElementById('intro_text').innerHTML = '';
                        document.getElementById('stats').innerHTML = '<img id="loading_icon" src="./assets/loading.gif" style="border-radius: 25px; background-color: white; padding: 1em;width: 4em; height: 4em; display:block; margin: auto;">';
                        // Get functions first, then load the page
                        get_wrapper_version_for_admin(parsedData);
                        return;
                    } else {
                        document.getElementById('results_error').innerHTML = "Wrapped data not found for user. Please try again from the admin pages.";
                    }
                } catch(error) {
                    console.log("Error loading viewWrappedAsUser data: " + error);
                    document.getElementById('results_error').innerHTML = "Failed to load wrapped data.";
                }
            }

            // If a hash is received, attempt to load shared link
            if(hash !== null) {
                document.getElementById('loading').style.display = "none";
                link_mode = true;
                document.getElementById('intro_text').innerHTML = '';
                document.getElementById('stats').innerHTML = '<img id="loading_icon" src="./assets/loading.gif" style="border-radius: 25px; background-color: white; padding: 1em;width: 4em; height: 4em; display:block; margin: auto;">';
            }

            // Contact the Wrapperr API to get configuration details
            get_wrapper_version(link_mode, hash);

    }
}
