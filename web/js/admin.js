function topFunction() {
  document.body.scrollTop = 0; // For Safari
  document.documentElement.scrollTop = 0; // For Chrome, Firefox, IE and Opera
}

function login_menu(basic_auth) {
    topFunction();
    var html = '<h2>Admin login</h2>';
    
    html += '<form id="password_login_form" data-submit="log_in" data-basic-auth="' + (basic_auth === true) + '">'


    if(!basic_auth) {

        html += '<div class="form-group newline">';
        html += '<label for="username" title="The username chosen during first-time setup.">Username:</label>';
        html += '<input type="text" class="form-control" id="username" value="" placeholder="" minlength=4 autocomplete="on" required />';
        html += '</div>';

        html += '<div class="form-group newline">';
        html += '<label for="password" title="The password chosen during first-time setup.">Password:</label>';
        html += '<input type="password" class="form-control" id="password" value="" autocomplete="off" required />';
        html += '</div>';

    } else {

        html += '<div class="form-group newline"><span class="form-note">Your browser will ask for the admin username and password.</span></div>';

    }

    // Show the MFA code field only when the admin account has MFA enabled.
    // With HTTP Basic, the browser prompt carries the password and this
    // field the code.
    if(typeof mfa_enabled !== 'undefined' && mfa_enabled) {
        html += '<div class="form-group newline">';
        html += '<label for="mfa_code" title="The 6-digit code from your authenticator app.">MFA code:</label>';
        html += '<input type="text" class="form-control" id="mfa_code" value="" inputmode="numeric" autocomplete="one-time-code" placeholder="123456" required />';
        html += '</div>';
    }

    html += '<div class="form-group newline">';
    html += '<div class="form-message" id="password_login_form_error"></div>';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Log in", icon: "done.svg", id: "log_in_button", type: "submit"});
    html += '</div>';

    html += '</form>';
    document.getElementById("setup").innerHTML = html;
}

function log_in(basic_auth) {

    // Disable button
    document.getElementById("log_in_button").disabled = true;

    // Get variables. With HTTP Basic the browser supplies the username and
    // password after the server's challenge.
    var admin_login_form = {};
    if(!basic_auth) {
        password = document.getElementById('password').value;
        username = document.getElementById('username').value;

        admin_login_form = {"admin_password" : password, "admin_username" : username};
    }

    // Include the MFA code when the login form is showing the field.
    var mfa_field = document.getElementById('mfa_code');
    if(mfa_field) {
        admin_login_form["admin_mfa_code"] = mfa_field.value;
    }

    var admin_login_data = JSON.stringify(admin_login_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse API response. Response: ' + this.responseText)
                document.getElementById("log_in_button").disabled = false;
                var password_field = document.getElementById('password');
                if(password_field) { password_field.value = ''; }
                return;
            }
            
            if(result.error) {
                try {
                    showFormMessage('password_login_form_error', result.error, 'error');
                    document.getElementById("log_in_button").disabled = false;
                    document.getElementById('password').value = '';
                } catch(e) {
                    console.log("Failed to reset input fields. Error: " + e)
                }
            } else {
                // The server has set the session cookie.
                location.reload();
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "login/admin");
    xhttp.send(admin_login_data);
    return;
}

function set_password_form() {
    topFunction();
    var html = '<h2>Create admin</h2>';
    
    html += '<form id="password_form" data-submit="set_password">'

    html += '<div class="form-group newline">';
    html += '<label for="username" title="The username needed to log in as administrator and change the config-file remotely.">Set an admin username:</label>';
    html += '<input type="text" class="form-control" id="username" value="' + escapeHtml(username) + '" placeholder="" minlength=4 autocomplete="on" required />';
    html += '</div>';

    html += '<div class="form-group">';
    html += '<label for="password" title="The password needed to change the config-file remotely.">Set an admin password:</label>';
    html += '<input type="password" class="form-control" id="password" value="' + escapeHtml(password) + '" placeholder="" autocomplete="off" required />';
    html += '</div>';

    html += '<div class="form-group">';
    html += '<label for="password_2" title="The password needed to change the config-file remotely.">Repeat the password:</label>';
    html += '<input type="password" class="form-control" id="password_2" value="' + escapeHtml(password) + '" placeholder="" autocomplete="off" required />';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<div class="form-message" id="password_form_error"></div>';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Create account", icon: "done.svg", id: "create_admin_button", type: "submit"});
    html += '</div>';

    html += '</form>';
    document.getElementById("setup").innerHTML = html;
}

function set_password() {

    // Disable button
    document.getElementById("create_admin_button").disabled = true;

    // Check password match
    if(document.getElementById('password').value != document.getElementById('password_2').value) {
        showFormMessage('password_form_error', 'The passwords must match.', 'error');
        document.getElementById('password').value = "";
        document.getElementById('password_2').value = "";
        document.getElementById('password').focus();

        document.getElementById("create_admin_button").disabled = false;
        return false;
    } else {
        password = document.getElementById('password').value;
        username = document.getElementById('username').value;
    }

    admin_create_form = {"admin_password" : password, "admin_username" : username};

    var admin_create_data = JSON.stringify(admin_create_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse API response. Response: ' + this.responseText)
                document.getElementById("create_admin_button").disabled = false;
                return;
            }
            
            if(result.error) {
                showFormMessage('password_form_error', result.error, 'error');
                document.getElementById("create_admin_button").disabled = false;
            } else {
                location.reload();
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "create/admin");
    xhttp.send(admin_create_data);
    return;
}

function update_password_form() {
    topFunction();

    var html = '<div class="form-group newline">';
    html += buttonHtml({label: "Return", icon: "restart.svg", id: "admin_menu_return_button", action: "get_config"});
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<hr>';
    html += '</div>';
    
    html += '<form id="update_password_form">'

    html += '<div class="form-group newline">';
    html += '<label for="username" title="The username needed to log in as administrator and change the config-file remotely.">Update admin username:</label>';
    html += '<input type="text" class="form-control" id="username" value="' + escapeHtml(username) + '" placeholder="" minlength=4 autocomplete="on" required />';
    html += '</div>';

    html += '<div class="form-group">';
    html += '<label for="password" title="The password needed to change the config-file remotely.">Update admin password:</label>';
    html += '<input type="password" class="form-control" id="password" value="" placeholder="" autocomplete="off" required />';
    html += '</div>';

    html += '<div class="form-group">';
    html += '<label for="password_2" title="The password needed to change the config-file remotely.">Repeat the password:</label>';
    html += '<input type="password" class="form-control" id="password_2" value="" placeholder="" autocomplete="off" required />';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<label for="password_original" title="The current login password.">Current password:</label>';
    html += '<input type="password" class="form-control" id="password_original" value="" placeholder="" autocomplete="off" required />';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += '<div class="form-message" id="password_form_error"></div>';
    html += '</div>';

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Update account", icon: "done.svg", id: "update_admin_button", action: "update_password", type: "submit"});
    html += '</div>';

    html += '</form>';

    // Multi-factor authentication (MFA) management. Independent of the password
    // form above; populated/refreshed by loadMfaSection(). Rendered as its own
    // <form> so it inherits the page's flex centering/spacing.
    html += '<div class="form-group newline">';
    html += '<hr>';
    html += '</div>';
    html += '<div class="form-group newline">';
    html += '<h3>Multi-factor authentication</h3>';
    html += '</div>';
    html += '<form id="mfa_section"><div class="form-group newline">Loading...</div></form>';

    document.getElementById("setup").innerHTML = html;

    loadMfaSection();
}

// loadMfaSection fetches the current MFA status and renders either the enable or
// disable controls into #mfa_section.
function loadMfaSection() {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            var section = document.getElementById("mfa_section");
            if(!section) { return; }

            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                section.innerHTML = 'Failed to load MFA status.';
                return;
            }

            renderMfaSection(result.mfa === true);
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/admin-state");
    xhttp.send();
}

// renderMfaSection draws the MFA controls based on whether MFA is currently enabled.
function renderMfaSection(enabled) {
    var section = document.getElementById("mfa_section");
    if(!section) { return; }

    var html = '';

    if(enabled) {
        html += '<div class="form-group newline"><span class="form-note">MFA is <b>enabled</b> for the admin account.</span></div>';
        html += '<div class="form-group newline">';
        html += '<label for="mfa_disable_password">Confirm admin password to disable:</label>';
        html += '<input type="password" class="form-control" id="mfa_disable_password" value="" autocomplete="off" />';
        html += '</div>';
        html += '<div class="form-group newline"><div class="form-message" id="mfa_error"></div></div>';
        html += '<div class="form-group newline">';
        html += buttonHtml({label: "Disable MFA", icon: "trash.svg", id: "mfa_disable_button", action: "mfa_disable", type: "button"});
        html += '</div>';
    } else {
        html += '<div class="form-group newline"><span class="form-note">MFA is <b>disabled</b>. Enable it to require a one-time code from an authenticator app at admin login.</span></div>';
        html += '<div class="form-group newline"><div class="form-message" id="mfa_error"></div></div>';
        html += '<div class="form-group newline">';
        html += buttonHtml({label: "Enable MFA", icon: "done.svg", id: "mfa_enroll_button", action: "mfa_enroll", type: "button"});
        html += '</div>';
    }

    section.innerHTML = html;
}

// mfa_enroll requests a new secret + QR code and renders the activation form.
function mfa_enroll() {
    var btn = document.getElementById("mfa_enroll_button");
    if(btn) { btn.disabled = true; }

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('mfa_error', 'Failed to parse API response.', 'error');
                return;
            }

            if(result.error) {
                showFormMessage('mfa_error', result.error, 'error');
                if(btn) { btn.disabled = false; }
                return;
            }

            renderMfaActivate(result.data);
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "mfa/enroll");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
}

// renderMfaActivate shows the QR code, manual secret, and the code-entry form.
function renderMfaActivate(data) {
    var section = document.getElementById("mfa_section");
    if(!section) { return; }

    var html = '';
    html += '<div class="form-group newline"><span class="form-note">Scan this QR code with your authenticator app, then enter the generated code to activate.</span></div>';
    html += '<div class="form-group newline">';
    html += '<img src="' + data.qr_code_base64 + '" alt="MFA QR code" class="mfa-qr" />';
    html += '</div>';
    html += '<div class="form-group newline"><span class="form-note">Or enter this secret manually:</span><br><code class="mfa-secret">' + escapeHtml(data.secret) + '</code></div>';
    // Keep the secret available for the activation request.
    html += '<input type="hidden" id="mfa_secret" value="' + escapeHtml(data.secret) + '" />';
    html += '<div class="form-group newline">';
    html += '<label for="mfa_activate_code">Authenticator code:</label>';
    html += '<input type="text" class="form-control" id="mfa_activate_code" value="" inputmode="numeric" autocomplete="one-time-code" placeholder="123456" />';
    html += '</div>';
    html += '<div class="form-group newline">';
    html += '<label for="mfa_activate_password">Current admin password:</label>';
    html += '<input type="password" class="form-control" id="mfa_activate_password" value="" autocomplete="current-password" />';
    html += '</div>';
    html += '<div class="form-group newline"><div class="form-message" id="mfa_error"></div></div>';
    html += '<div class="form-group">';
    html += buttonHtml({label: "Activate", icon: "done.svg", id: "mfa_activate_button", action: "mfa_activate", type: "button"});
    html += '</div>';
    html += '<div class="form-group">';
    html += buttonHtml({label: "Cancel", icon: "close.svg", id: "mfa_cancel_button", action: "loadMfaSection", type: "button"});
    html += '</div>';

    section.innerHTML = html;
}

// mfa_activate confirms the enrollment by sending the secret, the code and the
// admin password.
function mfa_activate() {
    var btn = document.getElementById("mfa_activate_button");
    if(btn) { btn.disabled = true; }

    var form = {
        "secret" : document.getElementById('mfa_secret').value,
        "admin_mfa_code" : document.getElementById('mfa_activate_code').value,
        "admin_password" : document.getElementById('mfa_activate_password').value
    };

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('mfa_error', 'Failed to parse API response.', 'error');
                return;
            }

            if(result.error) {
                showFormMessage('mfa_error', result.error, 'error');
                if(btn) { btn.disabled = false; }
                return;
            }

            loadMfaSection();
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "mfa/activate");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(JSON.stringify(form));
}

// mfa_disable clears MFA after confirming the admin password.
function mfa_disable() {
    var btn = document.getElementById("mfa_disable_button");
    if(btn) { btn.disabled = true; }

    var form = { "admin_password" : document.getElementById('mfa_disable_password').value };

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('mfa_error', 'Failed to parse API response.', 'error');
                return;
            }

            if(result.error) {
                showFormMessage('mfa_error', result.error, 'error');
                if(btn) { btn.disabled = false; }
                return;
            }

            loadMfaSection();
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "mfa/disable");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(JSON.stringify(form));
}

function update_password() {

    // Disable button
    document.getElementById("update_admin_button").disabled = true;

    // Check password match
    if(document.getElementById('password').value != document.getElementById('password_2').value) {
        showFormMessage('password_form_error', 'The passwords must match.', 'error');
        document.getElementById('password').value = "";
        document.getElementById('password_2').value = "";
        document.getElementById('password').focus();

        document.getElementById("update_admin_button").disabled = false;
        return false;
    } else {
        password = document.getElementById('password').value;
        password_original = document.getElementById('password_original').value;
        username = document.getElementById('username').value;
    }

    admin_create_form = {"admin_password" : password, "admin_password_original" : password_original, "admin_username" : username};

    var admin_create_data = JSON.stringify(admin_create_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('password_form_error', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Response: ' + this.responseText)
                document.getElementById("update_admin_button").disabled = false;
                return;
            }
            
            if(result.error) {
                showFormMessage('password_form_error', result.error, 'error');
                document.getElementById("update_admin_button").disabled = false;
            } else {
                // Changing the account ends every admin session, this one
                // included.
                end_session("admin", function() { location.reload(); });
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "update/admin");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(admin_create_data);
    return;
}

function loadAdminPage() {

    var html = `
    <div class="admin-button-group">
    <div class="form-group">`;
    html += buttonHtml({label: "Admin settings", icon: "config.svg", action: "update_password_form"});
    html += `</div>`;

    html += `<div class="form-group">`;
    html += buttonHtml({label: "Sign out", icon: "close.svg", id: "plex_signout_button", action: "sign_out"});
    html += `</div>
    </div>
    `;

    html += `<div class="form-group newline">`;
    html += `<hr>`;
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Tautulli settings", icon: "config.svg", id: "set_tautulli_settings", action: "TautulliPageRedirect"});
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Wrapperr settings", icon: "config.svg", id: "set_wrapperr_settings", action: "SettingsPageRedirect"});
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Wrapperr customization", icon: "config.svg", id: "set_wrapperr_customization", action: "CustomizationPageRedirect"});
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Caching", icon: "download.svg", id: "caching_menu", action: "CachingPageRedirect"});
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Log", icon: "document.svg", id: "log_menu", action: "LogsPageRedirect"});
    html += `</div>`;

    html += `<div class="form-group newline">`;
    html += buttonHtml({label: "Users", icon: "users.svg", id: "users_menu", action: "UsersPageRedirect"});
    html += `</div>`;

    document.getElementById("setup").innerHTML = html;

    if(timezone === '') {
        document.getElementById("set_wrapperr_settings").classList.add('btn-needs-setup');
        document.getElementById("caching_menu").disabled = true;
    }

    if(wrapped_start === '' || wrapped_end === '') {
        document.getElementById("set_wrapperr_customization").classList.add('btn-needs-setup');
        document.getElementById("caching_menu").disabled = true;
    }

    if(tautulli[0].tautulli_ip === '' || tautulli[0].tautulli_apikey === '' || tautulli[0].tautulli_length === '' || tautulli[0].tautulli_port == 0 || tautulli[0].tautulli_length == 0) {
        document.getElementById("set_tautulli_settings").classList.add('btn-needs-setup');
        document.getElementById("caching_menu").disabled = true;
    }

    if(!use_logs) {
        document.getElementById("log_menu").disabled = true;
    }
}

registerActions({
    log_in: function(form) { log_in(form.getAttribute("data-basic-auth") === "true"); },
    set_password: function() { set_password(); },
    update_password: function() { update_password(); },
    update_password_form: function() { update_password_form(); },
    loadMfaSection: function() { loadMfaSection(); },
    mfa_activate: function() { mfa_activate(); },
    mfa_disable: function() { mfa_disable(); },
    mfa_enroll: function() { mfa_enroll(); }
});
