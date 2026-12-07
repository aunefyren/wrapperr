// adminPageHeaderHtml is the top of every admin sub-page (STYLE_GUIDE.md §4.2):
// the Return button, then a rule.
function adminPageHeaderHtml() {
    var html = '<div class="form-group newline">';
    html += buttonHtml({label: "Return", icon: "restart.svg", id: "admin_menu_return_button", action: "AdminPageRedirect"});
    html += '</div>';
    html += '<div class="form-group newline"><hr></div>';
    return html;
}

// adminFormMessageHtml is the result line above a page's primary button (§7).
function adminFormMessageHtml(id) {
    return '<div class="form-group newline"><div class="form-message" id="' + id + '"></div></div>';
}

// showAdminPageError replaces the page body with an error and a Reload button,
// for failures that leave nothing to work with (§7).
function showAdminPageError(text) {
    var html = '<div class="form-group newline"><div class="form-message" id="admin_page_error"></div></div>';
    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Reload", icon: "synchronize.svg", id: "admin_page_reload", action: "reload_page"});
    html += '</div>';
    document.getElementById("setup").innerHTML = html;
    showFormMessage("admin_page_error", text, "error");
}

function topFunction() {
  document.body.scrollTop = 0; // For Safari
  document.documentElement.scrollTop = 0; // For Chrome, Firefox, IE and Opera
}

function get_wrapper_version() {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse Wrapperr version. Response: ' + this.responseText)
                showAdminPageError("The API response could not be read. Check that Wrapperr is running, then reload.");
                return;
            }
            
            if(!result.error) {
                document.getElementById('github_link').textContent = 'GitHub (' + result.wrapperr_version + ')';

                if(result.application_name && result.application_name !== '') {
                    document.getElementById('application_name').textContent = result.application_name + ' Setup';
                    document.title = result.application_name;
                }

                if(result.wrapperr_root != "") {
                    api_url = window.location.origin + "/" + result.wrapperr_root + "/api/";
                    console.log("URL: " + api_url)
                }

                get_admin_state(result.basic_auth);
            } else {
              
                get_admin_state(false);

            }

        } else if(this.readyState == 4 && this.status !== 200) {
            var html = '<h2>' + this.status + ' Error</h2>';
            html += '<p>The API did not respond correctly.</p>';
            document.getElementById("setup").innerHTML = html;
        }
    };
    xhttp.withCredentials = true;

    // Get the root without "/admin*"
    root = window.location.pathname.replace(/\/admin.*/gm, '') // Remove /admin and any later chars

    // Maybe add trailing slash depending on the end of "window.location.origin"
    var trailingslash = ""
    if(window.location.origin.charAt(window.location.origin.length-1) != "/") {
        trailingslash = "/"
    }

    // Reach the API to get URL base
    xhttp.open("post", root + trailingslash + "api/get/wrapperr-version");
    xhttp.send();
    return;
}

// Get admin configuration state
function get_admin_state(basic_auth) {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse API response. Response: ' + this.responseText)
                return;
            }
            
            if(result.error) {
                console.log(result.error);
            } else if(!result.data) {
                first_time = true;
                set_password_form();
            } else {
                // Remember whether the admin account requires an MFA code so the
                // login form can show the code field.
                mfa_enabled = result.mfa;

                // The session cookie is HttpOnly, so the page cannot see it.
                // The reply says whether a valid one is present.
                if(result.session) {
                    validate_cookie_admin(basic_auth);
                } else {
                    login_menu(basic_auth);
                }
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/admin-state");
    xhttp.send();
    return;
}

// Validate admin login
function validate_cookie_admin(basic_auth) {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                console.log('Failed to parse API response. Response: ' + this.responseText)
                login_menu(basic_auth);
                return;
            }

            if(result.error) {
                // No session, or an expired one.
                login_menu(basic_auth);
            } else {
                get_config();
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "validate/admin");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

// Get config for admin to configure
function get_config() {

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {

            try {
                var result = JSON.parse(this.responseText);
            }
            catch {
                showAdminPageError("The API response could not be read. Check that Wrapperr is running, then reload.");
                return;
            }
			
            if(result.error) {
                showAdminPageError(result.error);
            } else {
                tautulli = result.data.tautulli_config;

                timezone = result.data.timezone;
                create_share_links = result.data.create_share_links;
                plex_auth = result.data.plex_auth;
                basic_auth = result.data.basic_auth;
                use_cache = result.data.use_cache;
				use_logs = result.data.use_logs;
                clientID = result.data.clientID;
                wrapperr_root = result.data.wrapperr_root;
                trusted_proxies = result.data.trusted_proxies || '';
                application_name_str = result.data.application_name;
                application_url_str = result.data.application_url;
                winter_theme = result.data.winter_theme;

                wrapped_start = new Date(0);
                wrapped_start.setUTCSeconds(result.data.wrapped_start);

                wrapped_end = new Date(0);
                wrapped_end.setUTCSeconds(result.data.wrapped_end);

                wrapped_dynamic = result.data.wrapped_dynamic
                wrapped_dynamic_days = result.data.wrapped_dynamic_days

                stats_order_by_plays = result.data.wrapperr_customize.stats_order_by_plays;
                stats_order_by_duration = result.data.wrapperr_customize.stats_order_by_duration;

                wrapperr_front_page_title = result.data.wrapperr_customize.wrapperr_front_page_title;
                wrapperr_front_page_subtitle = result.data.wrapperr_customize.wrapperr_front_page_subtitle;
                wrapperr_front_page_search_title = result.data.wrapperr_customize.wrapperr_front_page_search_title;
                stats_intro_title = result.data.wrapperr_customize.stats_intro_title;
                stats_intro_subtitle = result.data.wrapperr_customize.stats_intro_subtitle;
                stats_outro_title = result.data.wrapperr_customize.stats_outro_title;
                stats_outro_subtitle = result.data.wrapperr_customize.stats_outro_subtitle;
                stats_top_list_length = result.data.wrapperr_customize.stats_top_list_length;
                enable_posters = result.data.wrapperr_customize.enable_posters || false;
                poster_cache_max_age_days = result.data.wrapperr_customize.poster_cache_max_age_days || 30;
                obfuscate_other_users = result.data.wrapperr_customize.obfuscate_other_users;

                get_user_movie_stats = result.data.wrapperr_customize.get_user_movie_stats;
                get_user_movie_stats_title = result.data.wrapperr_customize.get_user_movie_stats_title;
                get_user_movie_stats_subtitle = result.data.wrapperr_customize.get_user_movie_stats_subtitle;
                get_user_movie_stats_subsubtitle = result.data.wrapperr_customize.get_user_movie_stats_subsubtitle;
                get_user_movie_stats_subtitle_one = result.data.wrapperr_customize.get_user_movie_stats_subtitle_one;
                get_user_movie_stats_subsubtitle_one = result.data.wrapperr_customize.get_user_movie_stats_subsubtitle_one;
                get_user_movie_stats_subtitle_none = result.data.wrapperr_customize.get_user_movie_stats_subtitle_none;
                get_user_movie_stats_subsubtitle_none = result.data.wrapperr_customize.get_user_movie_stats_subsubtitle_none;
                get_user_movie_stats_top_movie = result.data.wrapperr_customize.get_user_movie_stats_top_movie;
                get_user_movie_stats_top_movie_plural = result.data.wrapperr_customize.get_user_movie_stats_top_movie_plural;
                get_user_movie_stats_movie_completion_title = result.data.wrapperr_customize.get_user_movie_stats_movie_completion_title;
                get_user_movie_stats_movie_completion_title_plural = result.data.wrapperr_customize.get_user_movie_stats_movie_completion_title_plural;
                get_user_movie_stats_movie_completion_subtitle = result.data.wrapperr_customize.get_user_movie_stats_movie_completion_subtitle;
                get_user_movie_stats_pause_title = result.data.wrapperr_customize.get_user_movie_stats_pause_title;
                get_user_movie_stats_pause_subtitle = result.data.wrapperr_customize.get_user_movie_stats_pause_subtitle;
                get_user_movie_stats_pause_title_one = result.data.wrapperr_customize.get_user_movie_stats_pause_title_one;
                get_user_movie_stats_pause_subtitle_one = result.data.wrapperr_customize.get_user_movie_stats_pause_subtitle_one;
                get_user_movie_stats_pause_title_none = result.data.wrapperr_customize.get_user_movie_stats_pause_title_none;
                get_user_movie_stats_pause_subtitle_none = result.data.wrapperr_customize.get_user_movie_stats_pause_subtitle_none;
                get_user_movie_stats_oldest_title = result.data.wrapperr_customize.get_user_movie_stats_oldest_title;
                get_user_movie_stats_oldest_subtitle = result.data.wrapperr_customize.get_user_movie_stats_oldest_subtitle;
                get_user_movie_stats_oldest_subtitle_pre_1950 = result.data.wrapperr_customize.get_user_movie_stats_oldest_subtitle_pre_1950;
                get_user_movie_stats_oldest_subtitle_pre_1975 = result.data.wrapperr_customize.get_user_movie_stats_oldest_subtitle_pre_1975;
                get_user_movie_stats_oldest_subtitle_pre_2000 = result.data.wrapperr_customize.get_user_movie_stats_oldest_subtitle_pre_2000;
                get_user_movie_stats_spent_title = result.data.wrapperr_customize.get_user_movie_stats_spent_title;
                get_user_movie_stats_birth_decade = result.data.wrapperr_customize.get_user_movie_stats_birth_decade;
                get_user_movie_stats_birth_decade_title = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_title;
                get_user_movie_stats_birth_decade_subtitle = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_subtitle;
                get_user_movie_stats_birth_decade_title_recent = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_title_recent;
                get_user_movie_stats_birth_decade_subtitle_recent = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_subtitle_recent;
                get_user_movie_stats_birth_decade_title_ancient = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_title_ancient;
                get_user_movie_stats_birth_decade_subtitle_ancient = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_subtitle_ancient;
                get_user_movie_stats_birth_decade_title_error = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_title_error;
                get_user_movie_stats_birth_decade_subtitle_error = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_subtitle_error;
                get_user_movie_stats_birth_decade_chart_title = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_chart_title;
                get_user_movie_stats_birth_decade_chart_legend = result.data.wrapperr_customize.get_user_movie_stats_birth_decade_chart_legend;

                get_user_show_stats = result.data.wrapperr_customize.get_user_show_stats;
                get_user_show_stats_buddy = result.data.wrapperr_customize.get_user_show_stats_buddy;
                get_user_show_stats_title = result.data.wrapperr_customize.get_user_show_stats_title;
                get_user_show_stats_subtitle = result.data.wrapperr_customize.get_user_show_stats_subtitle;
                get_user_show_stats_subsubtitle = result.data.wrapperr_customize.get_user_show_stats_subsubtitle;
                get_user_show_stats_subtitle_one = result.data.wrapperr_customize.get_user_show_stats_subtitle_one;
                get_user_show_stats_subsubtitle_one = result.data.wrapperr_customize.get_user_show_stats_subsubtitle_one;
                get_user_show_stats_subtitle_none = result.data.wrapperr_customize.get_user_show_stats_subtitle_none;
                get_user_show_stats_subsubtitle_none = result.data.wrapperr_customize.get_user_show_stats_subsubtitle_none;
                get_user_show_stats_top_show = result.data.wrapperr_customize.get_user_show_stats_top_show;
                get_user_show_stats_top_show_plural = result.data.wrapperr_customize.get_user_show_stats_top_show_plural;
                get_user_show_stats_spent_title = result.data.wrapperr_customize.get_user_show_stats_spent_title;
                get_user_show_stats_most_played_title = result.data.wrapperr_customize.get_user_show_stats_most_played_title;
                get_user_show_stats_most_played_subtitle = result.data.wrapperr_customize.get_user_show_stats_most_played_subtitle;
                get_user_show_stats_buddy_title = result.data.wrapperr_customize.get_user_show_stats_buddy_title;
                get_user_show_stats_buddy_subtitle = result.data.wrapperr_customize.get_user_show_stats_buddy_subtitle;
                get_user_show_stats_buddy_title_none = result.data.wrapperr_customize.get_user_show_stats_buddy_title_none;
                get_user_show_stats_buddy_subtitle_none = result.data.wrapperr_customize.get_user_show_stats_buddy_subtitle_none;
                get_user_show_stats_birth_decade = result.data.wrapperr_customize.get_user_show_stats_birth_decade;
                get_user_show_stats_birth_decade_title = result.data.wrapperr_customize.get_user_show_stats_birth_decade_title;
                get_user_show_stats_birth_decade_subtitle = result.data.wrapperr_customize.get_user_show_stats_birth_decade_subtitle;
                get_user_show_stats_birth_decade_title_recent = result.data.wrapperr_customize.get_user_show_stats_birth_decade_title_recent;
                get_user_show_stats_birth_decade_subtitle_recent = result.data.wrapperr_customize.get_user_show_stats_birth_decade_subtitle_recent;
                get_user_show_stats_birth_decade_title_ancient = result.data.wrapperr_customize.get_user_show_stats_birth_decade_title_ancient;
                get_user_show_stats_birth_decade_subtitle_ancient = result.data.wrapperr_customize.get_user_show_stats_birth_decade_subtitle_ancient;
                get_user_show_stats_birth_decade_title_error = result.data.wrapperr_customize.get_user_show_stats_birth_decade_title_error;
                get_user_show_stats_birth_decade_subtitle_error = result.data.wrapperr_customize.get_user_show_stats_birth_decade_subtitle_error;
                get_user_show_stats_birth_decade_chart_title = result.data.wrapperr_customize.get_user_show_stats_birth_decade_chart_title;
                get_user_show_stats_birth_decade_chart_legend = result.data.wrapperr_customize.get_user_show_stats_birth_decade_chart_legend;

                get_user_music_stats = result.data.wrapperr_customize.get_user_music_stats;
                get_user_music_stats_title = result.data.wrapperr_customize.get_user_music_stats_title;
                get_user_music_stats_subtitle = result.data.wrapperr_customize.get_user_music_stats_subtitle;
                get_user_music_stats_subsubtitle = result.data.wrapperr_customize.get_user_music_stats_subsubtitle;
                get_user_music_stats_subtitle_one = result.data.wrapperr_customize.get_user_music_stats_subtitle_one;
                get_user_music_stats_subsubtitle_one = result.data.wrapperr_customize.get_user_music_stats_subsubtitle_one;
                get_user_music_stats_subtitle_none = result.data.wrapperr_customize.get_user_music_stats_subtitle_none;
                get_user_music_stats_subsubtitle_none = result.data.wrapperr_customize.get_user_music_stats_subsubtitle_none;
                get_user_music_stats_top_track = result.data.wrapperr_customize.get_user_music_stats_top_track;
                get_user_music_stats_top_track_plural = result.data.wrapperr_customize.get_user_music_stats_top_track_plural;
                get_user_music_stats_top_album_plural = result.data.wrapperr_customize.get_user_music_stats_top_album_plural;
                get_user_music_stats_top_artist_plural = result.data.wrapperr_customize.get_user_music_stats_top_artist_plural;
                get_user_music_stats_spent_title = result.data.wrapperr_customize.get_user_music_stats_spent_title;
                get_user_music_stats_spent_subtitle = result.data.wrapperr_customize.get_user_music_stats_spent_subtitle;
                get_user_music_stats_oldest_album_title = result.data.wrapperr_customize.get_user_music_stats_oldest_album_title;
                get_user_music_stats_oldest_album_subtitle = result.data.wrapperr_customize.get_user_music_stats_oldest_album_subtitle;

                get_year_stats_title = result.data.wrapperr_customize.get_year_stats_title;
                get_year_stats_subtitle = result.data.wrapperr_customize.get_year_stats_subtitle;
                get_year_stats_subsubtitle = result.data.wrapperr_customize.get_year_stats_subsubtitle;
                get_year_stats_movies = result.data.wrapperr_customize.get_year_stats_movies;
                get_year_stats_movies_title = result.data.wrapperr_customize.get_year_stats_movies_title;
                get_year_stats_movies_duration_title = result.data.wrapperr_customize.get_year_stats_movies_duration_title;
                get_year_stats_shows = result.data.wrapperr_customize.get_year_stats_shows;
                get_year_stats_shows_title = result.data.wrapperr_customize.get_year_stats_shows_title;
                get_year_stats_shows_duration_title = result.data.wrapperr_customize.get_year_stats_shows_duration_title;
                get_year_stats_music = result.data.wrapperr_customize.get_year_stats_music;
                get_year_stats_music_title = result.data.wrapperr_customize.get_year_stats_music_title;
                get_year_stats_music_duration_title = result.data.wrapperr_customize.get_year_stats_music_duration_title;
                get_year_stats_leaderboard = result.data.wrapperr_customize.get_year_stats_leaderboard;
                get_year_stats_leaderboard_numbers = result.data.wrapperr_customize.get_year_stats_leaderboard_numbers;
                get_year_stats_leaderboard_title = result.data.wrapperr_customize.get_year_stats_leaderboard_title;
                get_year_stats_duration_sum_title = result.data.wrapperr_customize.get_year_stats_duration_sum_title;
                
                wrapperr_and = result.data.wrapperr_customize.wrapperr_and;
                wrapperr_play = result.data.wrapperr_customize.wrapperr_play;
                wrapperr_play_plural = result.data.wrapperr_customize.wrapperr_play_plural;
                wrapperr_day = result.data.wrapperr_customize.wrapperr_day;
                wrapperr_day_plural = result.data.wrapperr_customize.wrapperr_day_plural;
                wrapperr_hour = result.data.wrapperr_customize.wrapperr_hour;
                wrapperr_hour_plural = result.data.wrapperr_customize.wrapperr_hour_plural;
                wrapperr_minute = result.data.wrapperr_customize.wrapperr_minute;
                wrapperr_minute_plural = result.data.wrapperr_customize.wrapperr_minute_plural;
                wrapperr_second = result.data.wrapperr_customize.wrapperr_second;
                wrapperr_second_plural = result.data.wrapperr_customize.wrapperr_second_plural;
                wrapperr_sort_plays = result.data.wrapperr_customize.wrapperr_sort_plays;
                wrapperr_sort_duration = result.data.wrapperr_customize.wrapperr_sort_duration;
                page_text = {};
                Object.keys(pageTextDefaults).forEach(function(key) {
                    page_text[key] = result.data.wrapperr_customize[key] || pageTextDefaults[key];
                });

                username = result.username;

                if(wrapperr_root !== "") {
                    root = "/" + wrapperr_root
                }

                loadAdminPage();
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/config");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
}

function sign_out() {
    end_session("admin", function() {
        window.location.href = (root || "") + "/admin";
    });
}

// toggle_hidden_form opens or closes a collapsible group (STYLE_GUIDE.md §5.8):
// a .form_hidden/.form_shown block, or any element using the hidden attribute.
// The button that did it gets aria-expanded.
function toggle_hidden_form(div_id, button) {
    var div = document.getElementById(div_id);
    var open;
    if(div.classList.contains('form_hidden') || div.classList.contains('form_shown')) {
        open = div.classList.contains('form_hidden');
        div.classList.toggle('form_hidden', !open);
        div.classList.toggle('form_shown', open);
    } else {
        open = div.hidden;
        div.hidden = !open;
    }
    if(button) {
        button.setAttribute('aria-expanded', open ? 'true' : 'false');
    }
}

function AdminPageRedirect() {
    window.location.href = root+"/admin";
}

function TautulliPageRedirect() {
    console.log(root)
    window.location.href = root+"/admin/tautulli";
}

function SettingsPageRedirect() {
    window.location.href = root+"/admin/settings";
}

function CustomizationPageRedirect() {
    window.location.href = root+"/admin/customization";
}

function CachingPageRedirect() {
    window.location.href = root+"/admin/caching";
}

function LogsPageRedirect() {
    window.location.href = root+"/admin/logs";
}

function UsersPageRedirect() {
    window.location.href = root+"/admin/users";
}

// Actions shared by every admin page (see registerActions in functions.js).
registerActions({
    AdminPageRedirect: function() { AdminPageRedirect(); },
    TautulliPageRedirect: function() { TautulliPageRedirect(); },
    SettingsPageRedirect: function() { SettingsPageRedirect(); },
    CustomizationPageRedirect: function() { CustomizationPageRedirect(); },
    CachingPageRedirect: function() { CachingPageRedirect(); },
    LogsPageRedirect: function() { LogsPageRedirect(); },
    UsersPageRedirect: function() { UsersPageRedirect(); },
    get_config: function() { get_config(); },
    sign_out: function() { sign_out(); }
});
