function loadAdminPage() {

    topFunction();

    var html = '<div>';
    html += adminPageHeaderHtml();

    html += '<form id="set_tautulli_form">'

    for(var i = 0; i < tautulli.length; i++) {

        if(tautulli.length > 1) {
            html += '<div class="form-group newline"><h3>Tautulli server ' + (i + 1) + '</h3></div>';
        }

        html += '<div class="form-group">';
        html += '<label for="tautulli_name_' + i + '" title="Just what we shall name your server.">Tautulli server name:</label>';
        html += '<input type="text" class="form-control" id="tautulli_name_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_name) + '" autocomplete="off" required placeholder="" required />';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_apikey_' + i + '" title="The API key is needed for Plex-Wrapped to interact with Tautulli. Commonly found at Tautulli->Settings->Web Interface->API Key. A saved key is hidden; leave it unchanged to keep it. It must be re-entered if the IP, port, URL base or HTTPS setting changes.">Tautulli API key:</label>';
        // The server only sends a placeholder for saved keys. "new-password" stops browsers autofilling the admin password here.
        html += '<input type="password" class="form-control" id="tautulli_apikey_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_apikey) + '" autocomplete="new-password" required placeholder="" />';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_ip_' + i + '" title="The IP address or domain that connects to Tautulli. No subfolders, as this is another setting, but subdomains can be defined.">IP or domain for Tautulli connection:</label>';
        html += '<input type="text" class="form-control" id="tautulli_ip_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_ip) + '" required placeholder="" />';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_port_' + i + '" title="The port Tautulli uses for connections. Typically 80 or 443 if a domain is used.">Port for Tautulli:</label>';
        html += '<input type="number" class="form-control" id="tautulli_port_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_port) + '" placeholder="" required />';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_length_' + i + '" title="The max amount of entries Tautulli responds with during API calls. Typically doesn\'t need to be changed, but if you have more than 5000 entries in a day, they won\'t be loaded.">Tautulli item length:</label>';
        html += '<input type="number" min="0" class="form-control" id="tautulli_length_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_length) + '" autocomplete="off" placeholder="" required />';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_root_' + i + '" title="Subfolder for Tautulli, no slashes needed at the beginning or end. It is the folder accessed after the main IP/domain. For example: \'tautulli.com/subfolder\' would mean you enter \'subfolder\' here.">Tautulli URL base: (Optional)</label>';
        html += '<input type="text" class="form-control" id="tautulli_root_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_root) + '" autocomplete="off" placeholder=""/>';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_libraries_' + i + '" title="Comma separated list of ID\'s to use for statistics. If none are given, it will search all.">Library IDs to use: (Optional)</label>';
        html += '<input type="text" class="form-control" id="tautulli_libraries_' + i + '" value="' + escapeHtml(tautulli[i].tautulli_libraries) + '" autocomplete="off" placeholder=""/>';
        html += '</div>';

        html += '<div class="row-break"></div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_https_' + i + '" title="Enable if your connection uses HTTPS.">Use HTTPS:</label>';
        html += '<input type="checkbox" class="form-control" id="tautulli_https_' + i + '" ';
        if(tautulli[i].tautulli_https) {
            html += 'checked="' + tautulli[i].tautulli_https + '" ';
        }
        html += '/>';
        html += '</div>';

        html += '<div class="form-group">';
        html += '<label for="tautulli_grouping_' + i + '" title="If Tautulli should group related plays into one entry.">Use Tautulli grouping:</label>';
        html += '<input type="checkbox" class="form-control" id="tautulli_grouping_' + i + '" ';
        if(tautulli[i].tautulli_grouping) {
            html += 'checked="' + tautulli[i].tautulli_grouping + '" ';
        }
        html += '/>';
        html += '</div>';

        html += '<div class="form-group newline admin-button-group">';
        html += buttonHtml({label: "Test Tautulli connection", icon: "synchronize.svg", id: "test_connection_" + i, action: "test_tautulli_connection", type: "button", className: "btn-neutral", data: {index: i}});
        if(tautulli.length > 1) {
            html += buttonHtml({label: "Remove Tautulli server", icon: "trash.svg", id: "remove_tautulli_" + i, action: "remove_tautulli_server", type: "button", data: {index: i}});
        }
        html += '</div>';
        html += adminFormMessageHtml('test_connection_' + i + '_message');

        html += '<div class="form-group newline">';
        html += '<hr>';
        html += '</div>';

    }

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Add Tautulli server", icon: "plus.svg", id: "add_tautulli_server", action: "additional_tautulli_server", type: "button"});
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<hr>';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<div class="warning">!<br>If you changed any server names you must clear the cache for Wrapperr to function.</div>';
    html += '</div>';

    html += '<div class="form-group" title="Clear the cache now to include the newest settings.">';
    html += '<label for="clear_cache">Clear cache now:<br>';
    html += '<input type="checkbox" class="form-control" id="clear_cache" checked /></label>';
    html += '</div>';

    html += '<div class="form-group" title="Delete all cached posters. They will be re-downloaded when needed.">';
    html += '<label for="clear_poster_cache">Clear photo cache now:<br>';
    html += '<input type="checkbox" class="form-control" id="clear_poster_cache" checked /></label>';
    html += '</div>';

    html += adminFormMessageHtml('tautulli_message');

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Save", icon: "done.svg", id: "set_tautulli_form_button", action: "set_tautulli_settings_call", type: "submit"});
    html += '</div>';

    html += '</form>';

    html += '</div>';

    document.getElementById("setup").innerHTML = html;
}

function additional_tautulli_server() {

    console.log("Saving current settings.")
    tautulli = set_tautulli_settings_call(true);

    tautulli_apikey = ""
    tautulli_ip = ""
    tautulli_port = ""
    tautulli_length = 5000
    tautulli_root = ""
    tautulli_libraries = ""
    tautulli_grouping = true
    tautulli_https = false
    tautulli_name = ""

    tautulli_object = {
        "tautulli_apikey" : tautulli_apikey,
        "tautulli_ip" : tautulli_ip,
        "tautulli_port" : tautulli_port,
        "tautulli_length" : tautulli_length,
        "tautulli_root" : tautulli_root,
        "tautulli_libraries" : tautulli_libraries,
        "tautulli_grouping" : tautulli_grouping,
        "tautulli_https" : tautulli_https,
        "tautulli_name" : ""
    };

    tautulli.push(tautulli_object);
    loadAdminPage();
    return;

}

function remove_tautulli_server(index) {

    if(tautulli.length < 2) {
        return
    }

    tautullinew = []

    for(var i = 0; i < tautulli.length; i++) {
        if(i !== index) {
            tautullinew.push(tautulli[i])
        }
    }

    tautulli = tautullinew
    loadAdminPage();
    return;

}

function set_tautulli_settings_call(dont_call_api) {

    document.getElementById("set_tautulli_form_button").disabled = true;

    var tautulli_settings_array = []

    for(var i = 0; i < 100; i++) {

        try {
            tautulli_apikey = document.getElementById('tautulli_apikey_' + i).value;
        } catch {
            break;
        }

        tautulli_apikey = document.getElementById('tautulli_apikey_' + i).value;
        tautulli_ip = document.getElementById('tautulli_ip_' + i).value;
        tautulli_port = parseInt(document.getElementById('tautulli_port_' + i).value);
        tautulli_length = parseInt(document.getElementById('tautulli_length_' + i).value);
        tautulli_root = document.getElementById('tautulli_root_' + i).value;
        tautulli_libraries = document.getElementById('tautulli_libraries_' + i).value;
        tautulli_grouping = document.getElementById('tautulli_grouping_' + i).checked;
        tautulli_https = document.getElementById('tautulli_https_' + i).checked;
        tautulli_name = document.getElementById('tautulli_name_' + i).value;

        if(tautulli_apikey === '') {
            document.getElementById("set_tautulli_form_button").disabled = false;
            showFormMessage('tautulli_message', 'API key is required for Tautulli to function.', 'error');
            document.getElementById('tautulli_apikey_' + i).focus();
            return;
        }

        if(tautulli_ip === '') {
            document.getElementById("set_tautulli_form_button").disabled = false;
            showFormMessage('tautulli_message', 'Tautulli IP is required for Tautulli to function.', 'error');
            document.getElementById('tautulli_ip_' + i).focus();
            return;
        }

        if(tautulli_name === '') {
            document.getElementById("set_tautulli_form_button").disabled = false;
            showFormMessage('tautulli_message', 'Tautulli server name is required for Tautulli to function.', 'error');
            document.getElementById('tautulli_name_' + i).focus();
            return;
        }

        if(tautulli_length == 0) {
            document.getElementById("set_tautulli_form_button").disabled = false;
            showFormMessage('tautulli_message', 'Tautulli item length is required for Tautulli to function.', 'error');
            document.getElementById('tautulli_length_' + i).focus();
            return;
        }

        if(tautulli_port == 0) {
            document.getElementById("set_tautulli_form_button").disabled = false;
            showFormMessage('tautulli_message', 'Tautulli port is required for Tautulli to function. Use 80 for HTTP, 443 for HTTPS.', 'error');
            document.getElementById('tautulli_port_' + i).focus();
            return;
        }

        tautulli_object = {
            "tautulli_apikey" : tautulli_apikey,
            "tautulli_ip" : tautulli_ip,
            "tautulli_port" : tautulli_port,
            "tautulli_length" : tautulli_length,
            "tautulli_root" : tautulli_root,
            "tautulli_libraries" : tautulli_libraries,
            "tautulli_grouping" : tautulli_grouping,
            "tautulli_https" : tautulli_https,
            "tautulli_name" : tautulli_name
        };

        tautulli_settings_array.push(tautulli_object)

    }

    if(tautulli_settings_array.length < 1) {
        showFormMessage('tautulli_message', "Failed to save Tautulli settings.", 'error');
        document.getElementById("set_tautulli_form_button").disabled = false;
        return
    }

    var name_array = []
    for(var i = 0; i < tautulli_settings_array.length; i++) {
        var found_name = false
        for(var j = 0; j < name_array.length; j++) {
            if(tautulli_settings_array[i].tautulli_name == name_array[j]) {
                found_name = true
            }
        }
        if(found_name) {
            showFormMessage('tautulli_message', "Tautulli server names must be unique.", 'error');
            document.getElementById("set_tautulli_form_button").disabled = false;
            return
        } else {
            name_array.push(tautulli_settings_array[i].tautulli_name)
        }
    }

    clear_cache = document.getElementById('clear_cache').checked;
    clear_poster_cache = document.getElementById('clear_poster_cache').checked;

    if(!dont_call_api) {
        set_tautulli_settings_call_two(clear_cache, clear_poster_cache, tautulli_settings_array)
    } else {
        return tautulli_settings_array
    }
}

function set_tautulli_settings_call_two(clear_cache, clear_poster_cache, tautulli_settings_array) {
    tautulli_settings_form = {
        "clear_cache" : clear_cache,
        "clear_poster_cache" : clear_poster_cache,
        "data_type" : "tautulli_config",
        "tautulli_config" : tautulli_settings_array,
        "wrapperr_data" : {},
        "wrapperr_customize" : {}
    };

    var tautulli_settings_data = JSON.stringify(tautulli_settings_form);

    console.log(tautulli_settings_data)
    //return;

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('tautulli_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Response: ' + this.responseText)
                document.getElementById("set_tautulli_form_button").disabled = false;
                return;
            }
            
            if(result.error) {
                showFormMessage('tautulli_message', result.error, 'error');
                document.getElementById("set_tautulli_form_button").disabled = false;
            } else {
                AdminPageRedirect();
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "set/config");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(tautulli_settings_data);
    return;
}

// setTestResult colours the test button (STYLE_GUIDE.md §5.2) and shows the
// reason under it. state: "neutral", "success" or "failure".
function setTestResult(tautulli_id, state, text) {
    var button = document.getElementById('test_connection_' + tautulli_id);
    button.classList.remove('btn-neutral', 'btn-success', 'btn-failure');
    button.classList.add('btn-' + state);
    showFormMessage('test_connection_' + tautulli_id + '_message', text || '', state === 'failure' ? 'error' : 'success');
}

function test_tautulli_connection(tautulli_id) {
    setButtonEnabled("test_connection_" + tautulli_id, false);
    setTestResult(tautulli_id, 'neutral', '');

    https_temp = document.getElementById('tautulli_https_' + tautulli_id).checked;
    ip_temp = document.getElementById('tautulli_ip_' + tautulli_id).value;
    root_temp = document.getElementById('tautulli_root_' + tautulli_id).value;
    port_temp = parseInt(document.getElementById('tautulli_port_' + tautulli_id).value);
    api_temp = document.getElementById('tautulli_apikey_' + tautulli_id).value;

    config_form = {"tautulli_https" : https_temp, "tautulli_apikey" : api_temp, "tautulli_port" : port_temp, "tautulli_root" : root_temp, "tautulli_ip" : ip_temp};

    var config_data = JSON.stringify(config_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            setButtonEnabled("test_connection_" + tautulli_id, true);
            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse API response. Response: ' + this.responseText)
                setTestResult(tautulli_id, 'failure', "The API response could not be read.");
                return;
            }

            if(result.error) {
                setTestResult(tautulli_id, 'failure', result.error);
            } else if(result.data) {
                setTestResult(tautulli_id, 'success', 'Connected to Tautulli.');
            } else {
                setTestResult(tautulli_id, 'failure', 'Could not connect to Tautulli. Check the IP, port, URL base, HTTPS setting and API key.');
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + 'get/tautulli-connection');
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(config_data);
}

registerActions({
    additional_tautulli_server: function() { additional_tautulli_server(); },
    set_tautulli_settings_call: function() { set_tautulli_settings_call(); },
    remove_tautulli_server: function(element) { remove_tautulli_server(Number(element.getAttribute("data-index"))); },
    test_tautulli_connection: function(element) { test_tautulli_connection(element.getAttribute("data-index")); }
});
