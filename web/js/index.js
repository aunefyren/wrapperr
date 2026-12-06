function cookie_login_actions(has_session) {

    // The session cookie is HttpOnly, so the page cannot see it. The version
    // reply says whether one is present; if so, validate it against Plex.
    if(has_session && !plex_identity) {
        validate_cookie_user();
    }

}

function wrapped_link_actions(hash) {

    hash_form = {
        "hash" : hash
    };

    var hash_data = JSON.stringify(hash_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                document.getElementById('stats').textContent = "API response can't be parsed.";
                console.log("API response can't be parsed. Response: " + this.responseText);
                reset_button();
                return;
            }

            if(result.error) {
                var statsDiv = document.getElementById('stats');
                statsDiv.innerHTML = '<p></p><img id="bored_image" class="illustration illustration-bored" src="assets/img/bored.svg" alt="">';
                statsDiv.querySelector('p').textContent = result.error;
            } else {
                results = result.content.data;
                functions = result.content.functions;
                load_page();
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/share-link");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(hash_data);
}

function sign_out() {

    end_session("user");
    document.getElementById('search_wrapped_form').hidden = true;
    document.getElementById('plex_login_form').hidden = false;
    document.getElementById("plex_login_button").disabled = false;
    document.getElementById("search_wrapped_button").disabled = true;
    document.getElementById('sign_out_div').hidden = true;

    if(document.getElementById('share_link_url')) {
        showShareLink('share_link', '');
    }

}

function search_wrapperr(){
    
    document.getElementById("search_wrapped_button").disabled = true;
    document.getElementById("plex_signout_button").disabled = true;
    showFormMessage('results_error', '');
    get_functions();

}

function plex_login(){

    if(!wrapperr_configured) {
        showFormMessage('results_error', pageText('wrapperr_not_configured'), 'error');
        return;
    }
    
    window_url = window.location.href.split('?')[0];

    var params = 'strong=true' + '&X-Plex-Product=Wrapperr' + '&X-Plex-Client-Identifier=' + client_key

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('results_error', pageText('wrapperr_api_error'), 'error');
                console.log("API response can't be parsed. Response: " + this.responseText);
                return;
            }

            //console.log(result);

            if(result.id == "" || result.code == "") {
                showFormMessage('results_error', pageText('wrapperr_plex_error'), 'error');

            } else {

                var base = (plex_public_url ? plex_public_url + "/auth" : "https://app.plex.tv/auth") + "#?"
                var forwardUrl = window_url + "?close_me=true"

                var url_build = base + "clientID=" + client_key + "&code=" + result.code + "&context%5Bdevice%5D%5Bproduct%5D=" + "Wrapperr" + "&forwardUrl=" + forwardUrl

                url = url_build;
                code = result.code;
                id = result.id;

                document.getElementById("plex_login_button").disabled = false;

            }
        }
    };
    xhttp.withCredentials = false;
    xhttp.open("post", (plex_public_url || "https://plex.tv") + "/api/v2/pins");
    xhttp.setRequestHeader('Content-type', 'application/x-www-form-urlencoded');
    xhttp.setRequestHeader('Accept', 'application/json');
    xhttp.send(params);

}

function pop_up_login() {

    document.getElementById('plex_login_button_text').textContent = pageText('wrapperr_loading');
    document.getElementById("plex_login_button").disabled = true;

    const openedWindow = window.open(
        url,
        "Plex Login",
        "width=500,height=750,resizable,scrollbars,popup=yes,toolbar=0,menubar=0,location=0,status=0",
    );

    if (openedWindow == null || typeof(openedWindow)=='undefined') {
        showFormMessage('results_error', pageText('wrapperr_popup_blocked'), "error");
        reset_button();
        return;
    }

    var timer = setInterval(function() { 
        if(openedWindow != null && typeof(openedWindow) !== 'undefined') {

            wait_for_close();

            clearInterval(timer);

        }
    }, 1000);


    function wait_for_close() {
        var timer = setInterval(function() { 
            if(openedWindow.closed) {
                
                check_token(code, id);

                clearInterval(timer);

            }
        }, 1000);
    }
}

function check_token(code, id) {

    auth_form = {
                    "code" : code,
                    "id" : id
                };

    var auth_data = JSON.stringify(auth_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('results_error', pageText('wrapperr_api_error'), 'error');
                console.log('API response can\'t be parsed. Response: ' + this.responseText);
                reset_button();
                return;
            }
            
            //console.log(result);

            if(result.error) {
                reset_button();
            } else {
                // The server has set the session cookie.
                location.reload();
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "login/plex-auth");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(auth_data);

}

function reset_button() {
    document.getElementById('plex_login_button_text').textContent = pageText('wrapperr_plex_sign_in');
    document.getElementById("plex_login_button").disabled = false;
}

function validate_cookie_user() {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('results_error', pageText('wrapperr_api_error'), 'error');
                console.log("API response can't be parsed. Response: " + this.responseText);
                reset_button();
                return;
            }
            
            //console.log(result);

            if(result.error) {
                // No session, or an expired one: keep the Plex sign-in.
                document.getElementById('search_wrapped_form').hidden = true;
                document.getElementById('sign_out_div').hidden = true;
                document.getElementById('plex_login_form').hidden = false;
            } else {
                document.getElementById('search_wrapped_form').hidden = false;
                document.getElementById('plex_login_form').hidden = true;
                document.getElementById('sign_out_div').hidden = false;
                document.getElementById("plex_login_button").disabled = true;
                document.getElementById("search_wrapped_button").disabled = false;
                get_user_links();
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "validate/plex-auth");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function get_user_links() {
    
    cookie_form = {};
    var cookie_data = JSON.stringify(cookie_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse Wrapperr links. Response: ' + this.responseText)
                return;
            }
            
            if(!result.error) {

                var container = document.getElementById('share_link_container');
                if(!document.getElementById('share_link_url')) {
                    container.innerHTML = shareLinkHtml('share_link', 'delete_link_user');
                }
                showShareLink('share_link', window.location.href.split('?')[0] + '?hash=' + result.data);

            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", "api/get/user-share-link");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(cookie_data);
    return;
}

// Helper function to get the API base URL
function get_api_base_url() {
    try {
        var window_location_str = window.location.toString();
        if(window_location_str.includes("?")) {
            url_array = window_location_str.split("?")
            var init_url = url_array[0]
        } else {
            var init_url = window_location_str
        }

        var last_char = init_url.charAt(init_url.length-1);
        if(last_char == "/") {
            return init_url
        } else {
            return init_url + "/"
        }
    } catch(e) {
        console.log("Error occured while guessing API URL. Error: " + e);
        return window.location.toString() + "/"
    }
}

// Helper function to apply common version result settings
function apply_version_result_settings(result, options) {
    options = options || {};

    // Admin-set wording for buttons and messages
    setPageText(result.wrapperr_text);

    // Set API URL if root is configured
    if(result.wrapperr_root != "") {
        api_url = window.location.origin + "/" + result.wrapperr_root + "/api/";
        if(options.logUrl) {
            console.log("URL: " + api_url)
        }
    }

    // Set the current version
    wrapperr_version = result.wrapperr_version;

    // Change the application name based on Wrapperr configuration
    if(result.application_name && result.application_name !== '') {
        if(options.setApplicationNameElement) {
            document.getElementById('application_name').textContent = result.application_name;
        }
        document.title = result.application_name;
        application_name = result.application_name;
    }

    // Set the theme option
    winter_theme = result.winter_theme;
    if(winter_theme) {
        document.getElementById('snowflakes').style.display = "block";
        document.getElementById('snowflakes2').style.display = "block";
        document.getElementById('background_image').style.backgroundImage = "url('assets/winter.webp')";
    }
}

// Contact the Wrapperr API and get configuration details. Start processes based on the result
function get_wrapper_version(link_mode, hash) {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            // Attempt to parse the JSON response
            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse Wrapperr version. Response: ' + this.responseText)
                document.getElementById("results_error_loading_screen").innerHTML = 'The API did not respond correctly.';
                return;
            }
            
            if(result.error) {
                document.getElementById('results_error_loading_screen').textContent = result.error;
                return;
            }

            // Apply common settings
            apply_version_result_settings(result, { logUrl: true, setApplicationNameElement: !link_mode });

            // If there was no error in the API request and link mode is not enabled
            if(!link_mode) {
                // Set the current version in the footer
                document.getElementById('github_link').textContent = 'GitHub (' + result.wrapperr_version + ')';

                // Set the client key in the JS variable
                client_key = result.client_key;

                // Only set when the server was started with a Plex endpoint override (local testing)
                plex_public_url = result.plex_public_url || "";

                // Change the title based on Wrapperr configuration
                if(result.wrapperr_front_page_title !== '') {
                    document.getElementById('wrapperr_front_page_title').innerHTML = ReplaceStandardStrings(result.wrapperr_front_page_title);
                }

                // Change the subtitle based on Wrapperr configuration
                if(result.wrapperr_front_page_subtitle !== '') {
                    document.getElementById('wrapperr_front_page_subtitle').innerHTML = ReplaceStandardStrings(result.wrapperr_front_page_subtitle);
                }

                // Set the 'configured' option in the JS variable
                wrapperr_configured = result.wrapperr_configured;
        
                // Change search function to use Plex search instead
                if(!result.plex_auth) {
                    wrapperr_search_function(result.wrapperr_front_page_search_title);
                }
                
                // If configured and using Plex Auth, call function
                // If not configured throw error
                if(result.plex_auth && wrapperr_configured) {
                    cookie_login_actions(result.user_session);
                    plex_login();
                } else if(!wrapperr_configured) {
                    showFormMessage('results_error', pageText('wrapperr_not_configured'), 'error');
                }   

                // Remove the loading screen after one second
                setTimeout(function(){
                    document.getElementById('loading').style.display = "none";
                },1000);
            } else {
                // Link mode
                console.log("Getting link page...");
                wrapped_link_actions(hash);
            }
        }
    };
    xhttp.withCredentials = true;
    var final_url = get_api_base_url();
    xhttp.open("post", final_url + "api/get/wrapperr-version");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function get_wrapper_version_for_admin(wrappedData) {
    // Get wrapper version and functions, then load the wrapped page
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse Wrapperr version. Response: ' + this.responseText);
                showFormMessage('results_error', pageText('wrapperr_api_error'), 'error');
                return;
            }
            
            if(result.error) {
                showFormMessage('results_error', result.error, 'error');
                return;
            }

            // Apply common settings
            apply_version_result_settings(result);

            // Get functions configuration
            get_functions_for_admin(wrappedData, result);
        }
    };
    xhttp.withCredentials = true;
    var final_url = get_api_base_url();
    xhttp.open("post", final_url + "api/get/wrapperr-version");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function get_functions_for_admin(wrappedData, versionResult) {
    // Get functions configuration
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse functions. Response: ' + this.responseText);
                showFormMessage('results_error', pageText('wrapperr_api_error'), 'error');
                return;
            }
            
            if(!result.error) {
                // Set functions from the response data (same structure as get_functions())
                functions = result.data.wrapperr_customize;
                functions.plex_auth = result.data.plex_auth;
                functions.create_share_links = result.data.create_share_links;
                functions.wrapperr_version = result.data.wrapperr_version;
                
                // Set results and load the page
                results = wrappedData;
                load_page(results);
            } else {
                showFormMessage('results_error', result.error, 'error');
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/functions");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function delete_link_user() {

    if(!confirm(pageText('wrapperr_share_link_delete_confirm'))) {
        return;
    }

    cookie_form = {};
    var cookie_data = JSON.stringify(cookie_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4 && this.status == 200) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse Wrapperr response. Response: ' + this.responseText)
                return;
            }
            
            if(!result.error) {
                showShareLink('share_link', '');
            } else {
                showFormMessage('share_link_message', result.error, 'error');
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "delete/user-share-link");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(cookie_data);
    return;
}

function wrapperr_search_function(searchTitle) {

    var html = '';
    
    html += '<div class="form-group">';
        html += `<label for="plex_identity" title="${escapeHtml(searchTitle)}">${escapeHtml(searchTitle)}</label>`;
        html += '<input type="text" class="form-control" id="plex_identity" value="" autocomplete="on" required />';
    html += '</div>';

    html += '<div class="form-group" id="search_wrapped_div">';
        html += buttonHtml({label: pageText("wrapperr_unwrap"), icon: "done.svg", id: "search_wrapped_button", action: "search_wrapperr_no_auth"});
    html += '</div>';

    html += '<div class="form-group" id="sign_out_div" hidden>';
        html += buttonHtml({label: pageText("wrapperr_sign_out"), icon: "close.svg", id: "plex_signout_button", action: "sign_out"});
    html += '</div>';

    document.getElementById('search_wrapped_form').innerHTML = html;
    document.getElementById('search_wrapped_form').hidden = false;
    document.getElementById('plex_login_form').hidden = true;
}

function search_wrapperr_no_auth(){

    document.getElementById("search_wrapped_button").disabled = true;
    showFormMessage('results_error', '');

    plex_identity = document.getElementById("plex_identity").value

    if(plex_identity == "") {
        showFormMessage('results_error', pageText('wrapperr_search_empty'), 'error');
        document.getElementById("search_wrapped_button").disabled = false;
        return;
    }

    get_functions();

}

// Front page actions (see registerActions in functions.js).
registerActions({
    search_wrapperr: function() { search_wrapperr(); },
    search_wrapperr_no_auth: function() { search_wrapperr_no_auth(); },
    sign_out: function() { sign_out(); },
    pop_up_login: function() { pop_up_login(); },
    delete_link_user: function() { delete_link_user(); }
});
