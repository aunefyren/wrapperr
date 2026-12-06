var loaded = false;

function get_stats() {

    var loading_icon = document.getElementById("loading_icon");

    stats_form = {
						"caching" : false,
                        "cache_limit": 0,
                        "plex_identity": plex_identity
                   };

    var stats_data = JSON.stringify(stats_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
				var result= JSON.parse(this.responseText);
			} catch(error) {
                if(this.responseText.includes('Maximum execution time of')) {
                    loading_icon.style.display = "none";
                    document.getElementById("search_wrapped_button").disabled = false;
                    document.getElementById("search_wrapped_button").style.opacity = '1';
                    document.getElementById("plex_signout_button").disabled = false;
                    document.getElementById("plex_signout_button").style.opacity = '1';
                    document.getElementById('results_error').innerHTML = 'PHP runtime exceeded and stopped execution. Admin must shorten wrapped period or perform caching.';
                } else {
                    console.log('Error: ' + error);
                    console.log(this.responseText);
                    loading_icon.style.display = "none";
                    document.getElementById("search_wrapped_button").disabled = false;
                    document.getElementById("search_wrapped_button").style.opacity = '1';
                    document.getElementById("plex_signout_button").disabled = false;
                    document.getElementById("plex_signout_button").style.opacity = '1';
                    document.getElementById('results_error').innerHTML = "API response can't be parsed.";
                }
                return;
			}
            if(result.error) {
                loading_icon.style.display = "none";
                document.getElementById("search_wrapped_button").disabled = false;
                document.getElementById("search_wrapped_button").style.opacity = '1';
                document.getElementById("plex_signout_button").disabled = false;
                document.getElementById("plex_signout_button").style.opacity = '1';
                document.getElementById('results_error').textContent = result.error;

            } else {
                results = result;
                load_page(results);
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/statistics");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(stats_data);

    loading_icon.style.display = "inline";
}

// --- Poster lazy-loading helpers ---------------------------------------------
// Posters are downloaded by the backend in the background, so a freshly requested
// poster may 404 on first paint. posterImgTag() emits an <img> with data-poster-*
// attributes; a document-level error listener passes failed ones to
// handlePosterError(), which asks the backend to fetch the poster, retries a few
// times, then applies the element's fallback (hide / hide parent / illustration).

// posterImgTag builds an <img> HTML string for a cached poster.
// opts: { className, style, alt, fallback } where fallback is "hide",
// "hide-parent", or a URL to an illustration to swap in on final failure.
// posterFileKey is the name of the cached file: the metadata ID in the thumb
// path (the server names files after the image, not the rating key).
function posterFileKey(thumbPath, ratingKey) {
    var match = /^\/library\/metadata\/(\d+)\/thumb(\/\d+)?$/.exec(thumbPath || "");
    return match ? match[1] : String(ratingKey);
}

// hasPoster reports whether an item carries a poster reference the server can
// serve: the same allowlists as routes/open.go (validServerHash,
// validThumbPath). Anything else is answered with 400, so it is not requested
// and the item's illustration or hide fallback is used straight away.
function hasPoster(item) {
    return !!item && !!item.rating_key &&
        /^[a-f0-9]{16}$/.test(String(item.tautulli_server_hash || "")) &&
        /^\/library\/metadata\/\d+\/thumb(\/\d+)?$/.test(String(item.thumb || ""));
}

function posterImgTag(serverHash, ratingKey, thumbPath, opts) {
    opts = opts || {};
    var url = api_url + "get/poster/" + encodeURIComponent(serverHash) + "/" + encodeURIComponent(posterFileKey(thumbPath, ratingKey)) + ".jpg";
    var attrs = "";
    attrs += " class='" + escapeHtml(opts.className || "") + "'";
    attrs += " alt='" + escapeHtml(opts.alt || "Poster") + "'";
    if (opts.style) { attrs += " style='" + escapeHtml(opts.style) + "'"; }
    attrs += " data-poster-hash='" + escapeHtml(serverHash) + "'";
    attrs += " data-poster-key='" + escapeHtml(ratingKey) + "'";
    attrs += " data-poster-thumb='" + escapeHtml(encodeURIComponent(thumbPath || "")) + "'";
    attrs += " data-poster-fallback='" + escapeHtml(opts.fallback || "hide") + "'";
    attrs += " data-poster-retry='0'";
    return "<img src='" + escapeHtml(url) + "'" + attrs + "  />";
}

// requestPosterDownload asks the backend to fetch a missing poster (best effort).
function requestPosterDownload(serverHash, ratingKey, thumbPath) {
    if (!thumbPath) { return; }
    try {
        var xhttp = new XMLHttpRequest();
        xhttp.open("post", api_url + "download/poster");
        xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
        xhttp.send(JSON.stringify({
            server_hash: serverHash,
            rating_key: parseInt(ratingKey, 10),
            thumb_path: thumbPath
        }));
    } catch (e) { /* best effort, ignore */ }
}

var POSTER_MAX_RETRIES = 4;

// handlePosterError retries a failed poster load, then applies its fallback.
function handlePosterError(img) {
    var serverHash = img.getAttribute("data-poster-hash");
    var ratingKey = img.getAttribute("data-poster-key");
    var thumbPath = decodeURIComponent(img.getAttribute("data-poster-thumb") || "");
    var fallback = img.getAttribute("data-poster-fallback") || "hide";
    var attempts = parseInt(img.getAttribute("data-poster-retry") || "0", 10);

    if (attempts === 0) {
        // First failure: trigger a background download before retrying.
        requestPosterDownload(serverHash, ratingKey, thumbPath);
    }

    if (attempts < POSTER_MAX_RETRIES) {
        img.setAttribute("data-poster-retry", attempts + 1);
        setTimeout(function() {
            img.src = api_url + "get/poster/" + encodeURIComponent(serverHash) + "/" + encodeURIComponent(posterFileKey(thumbPath, ratingKey)) + ".jpg?r=" + (attempts + 1);
        }, 1200 * (attempts + 1));
        return;
    }

    // Out of retries: apply the fallback, and stop treating the element as a
    // poster so a failing illustration does not start the retries again.
    img.removeAttribute("data-poster-hash");
    if (fallback === "hide-parent" && img.parentElement) {
        img.parentElement.style.display = "none";
    } else if (fallback === "hide") {
        img.style.display = "none";
    } else {
        // Treat fallback as an illustration URL.
        img.classList.remove("special-poster");
        img.style.width = "15em";
        img.src = fallback;
    }
}
// -----------------------------------------------------------------------------

function load_page(data){

    // Remove snow and background
    document.getElementById('snowflakes').style.display = 'none';
    document.getElementById('snowflakes2').style.display = 'none';
    document.getElementById('background_image').style.display = 'none';

    // Set body background color to introduction
    document.getElementById("body").classList.add('color-red');
    
    // Enable changing background colors JS
    loaded = true;

    if(results.error) {
        document.getElementById('results_error').textContent = results.message;
        loading_icon.style.display = "none";
        search_button("SEARCH");
        return
    }

    // Find HTML elements and hide them
    var search_box = document.getElementById("search_input");
    var login_content = document.getElementById("login_content");
    var footer = document.getElementById("footer");
    search_box.style.display = "none";
    login_content.style.display = "none";
    footer.style.display = "none";

    // Load the introduction
    load_introduction();

    // Load the segments based on configuration
    if(!results.user.user_movies.error && functions.get_user_movie_stats) {
        load_movies();
    }
	
    if(!results.user.user_shows.error && functions.get_user_show_stats) {
        load_shows();
    }
	
	if(!results.user.user_music.error && functions.get_user_music_stats) {
        load_music();
    }

    if(!results.year_stats.error && (functions.get_year_stats_movies || functions.get_year_stats_shows || functions.get_year_stats_music)) {
        load_users();
    }

    // Load the outro
    load_outro();
}

//INTRODUCTION
function load_introduction() {
    var text = "";
    text += "<div class='boks' data-color='red' style='width: 100%; padding-bottom: 15em; padding-top: 15em; height:auto; background-color:none'>";

        text += "<div class='boks3'>";

            text += "<div class='boks2'>";
                text += '<img src="assets/img/finished-illustration.svg" style="width:100%; ">';
            text += "</div>";

            text += "<div class='boks2' style='margin: auto 0;'>";
                text += "<h1>" + ReplaceStandardStrings(functions.stats_intro_title) + "</h1>";
                text += "<h2>" + ReplaceStandardStrings(functions.stats_intro_subtitle) + "</h2>";
            text += "</div>";

        text += "</div>";

    text += "</div>";

    document.getElementById("search_results").innerHTML += text;
}

// Toggle list to plays or duration
// Sort toggles of the top lists, keyed by button id. Each holds functions that
// return the list sorted by plays and by duration. A list with a toggle starts
// sorted by duration, so the first click sorts it by plays.
var topListSorts = {};

function register_top_list_sort(button_id, sort) {
    sort.by_plays = false;
    topListSorts[button_id] = sort;
}

function sort_top_list(button) {
    var sort = topListSorts[button.id];
    if(!sort) {
        return;
    }
    sort.by_plays = !sort.by_plays;
    var array = sort.by_plays ? sort.plays() : sort.duration();
    if(sort.names) {
        top_list_names_sort_by(array, sort.title, sort.div_id, button.id, functions);
    } else {
        top_list_sort_by(array, sort.title, sort.music, sort.show, sort.year, sort.div_id, button.id, functions);
    }
}

function top_list_sort_by(array, title, music, show, year, div_id, button_id, functions_data) {
    document.getElementById(div_id).outerHTML = top_list(array, title, music, show, year, div_id);

    var button_text = document.getElementById(button_id + '_text');
    if(button_text.textContent.includes(functions_data.wrapperr_sort_plays)) {
        button_text.textContent = functions_data.wrapperr_sort_duration;
    } else {
        button_text.textContent = functions_data.wrapperr_sort_plays;
    }

}

//MOVIES
function load_movies() {
    var text = "";

    if(results.user.user_movies.data.movie_plays > 1) {

        text += "<div class='boks' data-color='orangered' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color: none;'>";

            // Get custom text fron functions
            text += "<div class='boks3'>";
                text += "<h1>" + escapeHtml(functions.get_user_movie_stats_title) + "</h1>";
            text += "</div>";

            // Replace custom string with movie plays
            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_movie_stats_subtitle) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_movie_stats_subsubtitle) + "</p>";
            text += "</div>";

            // Place stats
            text += "<div class='boks3'>";

                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('user_movies_data_movies_button', { plays: function() { return results.user.user_movies.data.movies_plays; }, duration: function() { return results.user.user_movies.data.movies_duration; }, title: functions.get_user_movie_stats_top_movie_plural, music: false, show: false, year: true, div_id: 'user_movies_data_movies' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="user_movies_data_movies_button" id="user_movies_data_movies_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="user_movies_data_movies_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.user.user_movies.data.movies_duration, functions.get_user_movie_stats_top_movie_plural, false, false, true, 'user_movies_data_movies');
                    } else {
                        text += top_list(results.user.user_movies.data.movies_plays, functions.get_user_movie_stats_top_movie_plural, false, false, true, 'user_movies_data_movies');
                    }

                text += "</div>";

                text += "<div class='boks2' style='padding: 0;'>";

                    text += "<div class='boks2'>";
                        text += completion_movie(results.user.user_movies.data.user_movie_finishing_percent, false, functions);
                    text += "</div>";

                    text += "<div class='boks2'>";
                        text += paused_movie(results.user.user_movies.data.user_movie_most_paused, false, functions);
                    text += "</div>";

                    if(!results.user.user_movies.data.user_movie_oldest.error) {
                        text += "<div class='boks2'>";
                            text += oldest_movie(results.user.user_movies.data.user_movie_oldest, functions);
                        text += "</div>";
                    }

                    text += "<div class='boks2'>";
                        text += you_spent(results.user.user_movies.data.movie_duration, 'movies', functions);
                    text += "</div>";

                    if(functions.get_user_movie_stats_birth_decade) {
                        text += "<div class='boks2'>";
                            text += movie_birth_decade_card(results.user.user_movies.data.user_movie_birth_decade, functions);
                        text += "</div>";
                    }

                text += "</div>";

            text += "</div>";
        text += "</div>";

    } else if(results.user.user_movies.data.movie_plays == 1) {

        text += "<div class='boks' data-color='orangered' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
                text += "<h1>" + ReplaceStandardStrings(functions.get_user_movie_stats_title) + "</h1>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_movie_stats_subtitle_one) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_movie_stats_subsubtitle_one) + "</p>";
            text += "</div>";

            text += "<div class='boks3'>";

                text += "<div class='boks2'>";
                    text += top_list(results.user.user_movies.data.movies_duration, functions.get_user_movie_stats_top_movie, false, false, true);
                text += "</div>";

                text += "<div class='boks2' style='padding: 0;'>";

                    text += "<div class='boks2'>";
                        text += completion_movie(results.user.user_movies.data.user_movie_finishing_percent, true, functions);
                    text += "</div>";

                    text += "<div class='boks2'>";
                        text += paused_movie(results.user.user_movies.data.user_movie_most_paused, true, functions);
                    text += "</div>";

                    if(functions.get_user_movie_stats_birth_decade && !results.user.user_movies.data.user_movie_birth_decade.error) {
                        text += "<div class='boks2'>";
                            text += movie_birth_decade_card(results.user.user_movies.data.user_movie_birth_decade, functions);
                        text += "</div>";
                    }

                text += "</div>";

            text += "</div>";
        text += "</div>";

    } else {

        text += "<div class='boks' data-color='orangered' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
				text += "<div class='boks2'>";
					text += "<div class='status'>";
						text += "<h1>" + ReplaceStandardStrings(functions.get_user_movie_stats_title) + "</h1>";
						text += "<h2>" + ReplaceStandardStrings(functions.get_user_movie_stats_subtitle_none) + "</h2>";
                        text += "<p>" + ReplaceStandardStrings(functions.get_user_movie_stats_subsubtitle_none) + "</p>";
						text += '<img src="assets/img/bored.svg" style="margin: auto; display: block; width: 15em;">';
					text += "</div>";
				text += "</div>";
            text += "</div>";

            text += "</div>";
    }
    document.getElementById("search_results").innerHTML += text;
}

//SHOWS
function load_shows() {
    var text = "";

    if(results.user.user_shows.data.show_plays > 1) {
        text += "<div class='boks' data-color='orangeyellow' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
                text += "<h1>" + escapeHtml(functions.get_user_show_stats_title) + "</h1>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_show_stats_subtitle) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_show_stats_subsubtitle) + "</p>";
            text += "</div>";

            text += "<div class='boks3'>";

                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('user_shows_data_shows_button', { plays: function() { return results.user.user_shows.data.shows_plays; }, duration: function() { return results.user.user_shows.data.shows_duration; }, title: functions.get_user_show_stats_top_show_plural, music: false, show: true, year: false, div_id: 'user_shows_data_shows' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="user_shows_data_shows_button" id="user_shows_data_shows_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="user_shows_data_shows_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.user.user_shows.data.shows_duration, functions.get_user_show_stats_top_show_plural, false, true, false, 'user_shows_data_shows');
                    } else {
                        text += top_list(results.user.user_shows.data.shows_plays, functions.get_user_show_stats_top_show_plural, false, true, false, 'user_shows_data_shows');
                    }
                
                text += "</div>";

                text += "<div class='boks2' style='padding: 0;'>";

                    if(results.user.user_shows.data.shows_duration.length > 0 && !results.user.user_shows.data.show_buddy.error && functions.get_user_show_stats_buddy) {
                        text += "<div class='boks2'>";
                            text += load_showbuddy(results.user.user_shows.data.show_buddy, results.user.user_shows.data.shows_duration[0], functions);
                        text += "</div>";
                    }
					
					if(results.user.user_shows.data.episode_duration_longest.plays != 0 && results.user.user_shows.data.episode_duration_longest.duration != 0) {
                        text += "<div class='boks2'>";
                            text += load_longest_episode(results.user.user_shows.data.episode_duration_longest, functions);
                        text += "</div>";
                    }

                    text += "<div class='boks2'>";
                        text += you_spent(results.user.user_shows.data.show_duration, 'shows', functions);
                    text += "</div>";

                    if(functions.get_user_show_stats_birth_decade) {
                        text += "<div class='boks2'>";
                            text += show_birth_decade_card(results.user.user_shows.data.user_show_birth_decade, functions);
                        text += "</div>";
                    }

                text += "</div>";

            text += "</div>";
        text += "</div>";

    } else if(results.user.user_shows.data.show_plays == 1) {

        text += "<div class='boks' data-color='orangeyellow' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
                text += "<h1>" + ReplaceStandardStrings(functions.get_user_show_stats_title) + "</h1>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_show_stats_subtitle_one) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_show_stats_subsubtitle_one) + "</p>";
            text += "</div>";

            text += "<div class='boks3'>";

                text += "<div class='boks2'>";
                    text += top_list(results.user.user_shows.data.shows_duration, functions.get_user_show_stats_top_show, false, true, false);
                text += "</div>";

                if(results.user.user_shows.data.shows_duration.length > 0 && !results.user.user_shows.data.show_buddy.error && functions.get_user_show_stats_buddy) {
                    text += "<div class='boks2'>";
                        text += load_showbuddy(results.user.user_shows.data.show_buddy, results.user.user_shows.data.shows_duration[0], functions);
                    text += "</div>";
                }
				
				if(results.user.user_shows.data.episode_duration_longest.plays != 0 && results.user.user_shows.data.episode_duration_longest.duration != 0) {
					text += "<div class='boks2'>";
						text += load_longest_episode(results.user.user_shows.data.episode_duration_longest, functions);
					text += "</div>";
				}

                if(functions.get_user_show_stats_birth_decade) {
                    text += "<div class='boks2'>";
                        text += show_birth_decade_card(results.user.user_shows.data.user_show_birth_decade, functions);
                    text += "</div>";
                }

            text += "</div>";
        text += "</div>";

    } else {

        text += "<div class='boks' data-color='orangeyellow' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
				text += "<div class='boks2'>";
					text += "<div class='status'>";
                        text += "<h1>" + ReplaceStandardStrings(functions.get_user_show_stats_title) + "</h1>";
						text += "<h2>" + ReplaceStandardStrings(functions.get_user_show_stats_subtitle_none) + "</h2>";
                        text += "<p>" + ReplaceStandardStrings(functions.get_user_show_stats_subsubtitle_none) + "</p>";
						text += '<img src="assets/img/bored.svg" style="margin: auto; display: block; width: 15em;">';
					text += "</div>";
				text += "</div>";
            text += "</div>";

            text += "</div>";
    }

    document.getElementById("search_results").innerHTML += text;
}

//MUSIC
function load_music() {
	var text = "";

    if(results.user.user_music.data.track_plays > 1) {
        text += "<div class='boks' data-color='mango' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
                text += "<h1>" + ReplaceStandardStrings(functions.get_user_music_stats_title) + "</h1>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_music_stats_subtitle.replaceAll('{track_count}', number_with_spaces(results.user.user_music.data.track_plays))) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_music_stats_subsubtitle) + "</p>";
            text += "</div>";

            text += "<div class='boks3'>";

                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('user_music_data_tracks_button', { plays: function() { return results.user.user_music.data.tracks_plays; }, duration: function() { return results.user.user_music.data.tracks_duration; }, title: functions.get_user_music_stats_top_track_plural, music: 'track', show: false, year: false, div_id: 'user_music_data_tracks' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="user_music_data_tracks_button" id="user_music_data_tracks_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="user_music_data_tracks_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }

                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.user.user_music.data.tracks_duration, functions.get_user_music_stats_top_track_plural, "track", false, false, 'user_music_data_tracks');
                    } else {
                        text += top_list(results.user.user_music.data.tracks_plays, functions.get_user_music_stats_top_track_plural, "track", false, false, 'user_music_data_tracks');
                    }

                text += "</div>";
				
				text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('user_music_data_albums_button', { plays: function() { return results.user.user_music.data.albums_plays; }, duration: function() { return results.user.user_music.data.albums_duration; }, title: functions.get_user_music_stats_top_album_plural, music: 'album', show: false, year: false, div_id: 'user_music_data_albums' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="user_music_data_albums_button" id="user_music_data_albums_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="user_music_data_albums_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.user.user_music.data.albums_duration, functions.get_user_music_stats_top_album_plural, "album", false, false, 'user_music_data_albums');
                    } else {
                        text += top_list(results.user.user_music.data.albums_plays, functions.get_user_music_stats_top_album_plural, "album", false, false, 'user_music_data_albums');
                    }

                text += "</div>";
				
				text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('user_music_data_artists_button', { plays: function() { return results.user.user_music.data.artists_plays; }, duration: function() { return results.user.user_music.data.artists_duration; }, title: functions.get_user_music_stats_top_artist_plural, music: 'artist', show: false, year: false, div_id: 'user_music_data_artists' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="user_music_data_artists_button" id="user_music_data_artists_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="user_music_data_artists_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }

                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.user.user_music.data.artists_duration, functions.get_user_music_stats_top_artist_plural, "artist", false, false, 'user_music_data_artists');
                    } else {
                        text += top_list(results.user.user_music.data.artists_plays, functions.get_user_music_stats_top_artist_plural, "artist", false, false, 'user_music_data_artists');
                    }
                    
                text += "</div>";

            text += "</div>";

            text += "<div class='boks3'>";
				
				text += "<div class='boks2' style='padding: 0;'>";

                    if(!results.user.user_music.data.user_album_oldest.error) {
                        text += "<div class='boks2'>";
                            text += oldest_album(results.user.user_music.data.user_album_oldest, functions);
                        text += "</div>";
					}

					text += "<div class='boks2'>";
						text += you_spent(results.user.user_music.data.track_duration, 'music', functions);
					text += "</div>";
				
				text += "</div>";

            text += "</div>";
        text += "</div>";

    } else if(results.user.user_music.data.track_plays == 1) {

        text += "<div class='boks' data-color='mango' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

            text += "<div class='boks3'>";
                text += "<h1>" + ReplaceStandardStrings(functions.get_user_music_stats_title) + "</h1>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<h2>" + ReplaceStandardStrings(functions.get_user_music_stats_subtitle_one) + "</h2>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<p>" + ReplaceStandardStrings(functions.get_user_music_stats_subsubtitle_one) + "</p>";
            text += "</div>";

            text += "<div class='boks3'>";
                text += "<div class='boks2'>";
                    text += top_list(results.user.user_music.data.tracks_duration, functions.get_user_music_stats_top_track, true, false, false);
                text += "</div>";
            text += "</div>";

        text += "</div>";

        } else {

            text += "<div class='boks' data-color='mango' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color:none;'>";

                text += "<div class='boks3'>";
					text += "<div class='boks2'>";
						text += "<div class='status'>";
							text += "<h1>" + ReplaceStandardStrings(functions.get_user_music_stats_title) + "</h1>";
							text += "<h2>" + ReplaceStandardStrings(functions.get_user_music_stats_subtitle_none) + "</h2>";
                            text += "<p>" + ReplaceStandardStrings(functions.get_user_music_stats_subsubtitle_none) + "</p>";
							text += '<img src="assets/img/bored.svg" style="margin: auto; display: block; width: 15em;">';
						text += "</div>";
					text += "</div>";
                text += "</div>";

            text += "</div>";
        }
	
	document.getElementById("search_results").innerHTML += text;
}

function oldest_movie(array, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";
            html += ReplaceStandardStrings(functions_data.get_user_movie_stats_oldest_title).replaceAll('{movie_title}', '<b>' + escapeHtml(array.title) + "</b> (" + escapeHtml(array.year) + ")");
            
            html += '<br>';
            html += '<br>';

            // Add poster
            if(functions_data.enable_posters && hasPoster(array)) {
                html += posterImgTag(array.tautulli_server_hash, array.rating_key, array.thumb, {
                    className: "special-poster", alt: "Movie Poster",
                    style: "margin: 1em auto; display: block;", fallback: "assets/img/old-man.svg"
                });
            } else {
                // Fallback to original illustration
                html += '<img src="assets/img/old-man.svg" style="margin: auto; display: block; width: 15em;">';
            }

            if(array.year < 1950) {
                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_oldest_subtitle_pre_1950);
            } else if(array.year < 1975) {
                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_oldest_subtitle_pre_1975);
            } else if(array.year < 2000) {
                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_oldest_subtitle_pre_2000);
            } else {
                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_oldest_subtitle);
            }
        html += "</div>";
    html += "</div>";

    return html;
}

function oldest_album(album, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";
            html += ReplaceStandardStrings(functions_data.get_user_music_stats_oldest_album_title).replaceAll('{album_title}', '<b>' + escapeHtml(album.parent_title) + "</b> (" + escapeHtml(album.year) + ")</b>").replaceAll('{album_artist}', escapeHtml(album.grandparent_title));
			html += "<br><br>";
            html += ReplaceStandardStrings(functions_data.get_user_music_stats_oldest_album_subtitle); 
			html += '<br><img src="assets/img/old-man.svg" style="margin: auto; display: block; width: 15em;">';
            
        html += "</div>";
    html += "</div>";

    return html;
}

function completion_movie(user_movie_finishing_percent, single, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";
            var str = JSON.stringify(user_movie_finishing_percent);

            if(str.includes('.')) {
                var percent = str.split('.');
                percent = percent[0] + '.' + percent[1].slice(0, 2);
            } else {
                var percent = str;
            }

            if(!single) {
                html += "<b>" + ReplaceStandardStrings(functions_data.get_user_movie_stats_movie_completion_title_plural.replaceAll('{movie_finish_percent}', percent)) + "</b>";
            } else {
                html += "<b>" + ReplaceStandardStrings(functions_data.get_user_movie_stats_movie_completion_title.replaceAll('{movie_finish_percent}', percent)) + "</b>";
            }
            
            if(user_movie_finishing_percent >= 90.0) {
                html += '<img src="assets/img/champion.svg" style="margin: 1em auto; display: block; width: 15em;">';
            } else {
                html += '<br><br>';
            }
            html += escapeHtml(functions_data.get_user_movie_stats_movie_completion_subtitle);
        html += "</div>";
    html += "</div>";

    return html;
}

function paused_movie(array, single, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        if(array.paused_counter > 0) {
            var pause_time = seconds_to_time(array.paused_counter, false);
            if(!single) {
                html += "<div class='stats'>";
                    html += ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_title).replaceAll('{movie_title}', '<b>' + escapeHtml(array.title) + '</b>' + ' (' + escapeHtml(array.year) + ')');
                    html += "<br>";
                    html += "<br>";

                    // Add poster
                    if(functions_data.enable_posters && hasPoster(array)) {
                        html += posterImgTag(array.tautulli_server_hash, array.rating_key, array.thumb, {
                            className: "special-poster", alt: "Movie Poster",
                            style: "margin: 1em auto; display: block;", fallback: "hide"
                        });
                    }

                    html += ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_subtitle.replaceAll('{pause_duration}', pause_time));
                html += "</div>";
            } else {
                html += "<div class='stats'>";
                    html += ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_title_one);
                    html += "<br>";
                    html += "<br>";

                    // Add poster
                    if(functions_data.enable_posters && hasPoster(array)) {
                        html += posterImgTag(array.tautulli_server_hash, array.rating_key, array.thumb, {
                            className: "special-poster", alt: "Movie Poster",
                            style: "margin: 1em auto; display: block;", fallback: "hide"
                        });
                    }

                    html += ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_subtitle_one.replaceAll('{pause_duration}', pause_time));
                html += "</div>";
            }
        } else {
            html += "<div class='stats'>";
                html += '<b>' + ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_title_none) + '</b>';
                html += '<br><img src="assets/img/awards.svg" style="margin: auto; display: block; width: 15em;">';
                html += "<br>";
                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_pause_subtitle_none);
            html += "</div>";
        }
    html += "</div>";

    return html;
}

function load_showbuddy(buddy_object, top_show, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";
            if(!buddy_object.error) {
                if(!buddy_object.buddy_found) {
                    html += ReplaceStandardStrings(functions_data.get_user_show_stats_buddy_title_none).replaceAll('{top_show_title}', '<b>' + escapeHtml(top_show.grandparent_title) + '</b>');
                    html += '<br>';

                    // Add show poster if available
                    if(functions_data.enable_posters && hasPoster(top_show)) {
                        html += posterImgTag(top_show.tautulli_server_hash, top_show.rating_key, top_show.thumb, {
                            className: "special-poster", alt: "Show Poster",
                            style: "margin: 1em auto; display: block;", fallback: "assets/img/quest.svg"
                        });
                    } else {
                        html += '<img src="assets/img/quest.svg" style="margin: auto; display: block; width: 15em;">';
                    }

                    html += '<br>';
                    html += ReplaceStandardStrings(functions_data.get_user_show_stats_buddy_subtitle_none);
                } else {
                    html += ReplaceStandardStrings(functions_data.get_user_show_stats_buddy_title).replaceAll('{top_show_title}', '<b>' + escapeHtml(top_show.grandparent_title) + '</b>').replaceAll('{buddy_username}', escapeHtml(buddy_object.buddy_name));
                    html += '<br>';

                    // Add show poster if available
                    if(functions_data.enable_posters && hasPoster(top_show)) {
                        html += posterImgTag(top_show.tautulli_server_hash, top_show.rating_key, top_show.thumb, {
                            className: "special-poster", alt: "Show Poster",
                            style: "margin: 1em auto; display: block;", fallback: "assets/img/social-event.svg"
                        });
                    } else {
                        html += '<img src="assets/img/social-event.svg" style="margin: auto; display: block; width: 15em;">';
                    }

                    var combined = parseInt(top_show.duration) + parseInt(buddy_object.buddy_duration);
                    var combined_2 = seconds_to_time(combined);
                    html += ReplaceStandardStrings(functions_data.get_user_show_stats_buddy_subtitle.replaceAll('{buddy_duration_sum}', combined_2).replaceAll('{top_show_title}', top_show.grandparent_title));
                }
            }
        html += "</div>";
    html += "</div>";

    return html;
}

function load_longest_episode(array, functions_data) {
    var html = "";

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";
            html += ReplaceStandardStrings(functions_data.get_user_show_stats_most_played_title).replaceAll('{show_episode}', '<b>' + escapeHtml(array.title) + '</b>').replaceAll('{show_title}', escapeHtml(array.grandparent_title));
			html += '<br><br>';

            // Add show poster if available
            if(functions_data.enable_posters && hasPoster(array)) {
                html += posterImgTag(array.tautulli_server_hash, array.rating_key, array.thumb, {
                    className: "special-poster", alt: "Show Poster",
                    style: "margin: 1em auto; display: block;", fallback: "hide"
                });
                html += '<br>';
            }

            html += ReplaceStandardStrings(functions_data.get_user_show_stats_most_played_subtitle.replaceAll('{episode_play_sum}', play_plays(array.plays)).replaceAll('{episode_duration_sum}', seconds_to_time(array.duration, false)));
        html += "</div>";
    html += "</div>";

    return html;
}

/**
 * Renders a birth decade age prediction card with media-specific text strings.
 * @param {Object} birthDecadeData - The birth decade calculation results
 * @param {Object} configStrings - Config strings object containing media-specific text
 * @param {string} mediaType - Either 'movie' or 'show'
 * @returns {string} HTML string for the card
 */
function renderBirthDecadeCard(birthDecadeData, configStrings, mediaType) {
    var html = "";

    // Build config key prefix based on media type
    var prefix = 'get_user_' + mediaType + '_stats_birth_decade_';

    html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
        html += "<div class='stats'>";

        if(!birthDecadeData.error) {
            var birth_year = birthDecadeData.estimated_birth_year;
            var age = birthDecadeData.estimated_age;
            var birth_decade = birthDecadeData.estimated_birth_decade;
            var peak_year = birthDecadeData.nostalgia_peak_year;

            if(birth_year >= 2010) {
                // Recent/future birth year case
                html += "<b>" + ReplaceStandardStrings(
                    configStrings[prefix + 'title_recent']
                        .replaceAll('{peak_year}', peak_year)
                ).replaceAll('{age}', '<span style="font-size:1.2em;">' + escapeHtml(age) + '</span>') + "</b>";
                html += '<br><br>';
                html += ReplaceStandardStrings(
                    configStrings[prefix + 'subtitle_recent']
                        .replaceAll('{peak_year}', peak_year)
                );
            } else if(birth_year < 1920) {
                // Ancient birth year case
                html += "<b>" + ReplaceStandardStrings(
                    configStrings[prefix + 'title_ancient']
                ).replaceAll('{age}', '<span style="font-size:1.2em;">' + escapeHtml(age) + '</span>') + "</b>";
                html += '<br><br>';
                html += ReplaceStandardStrings(
                    configStrings[prefix + 'subtitle_ancient']
                        .replaceAll('{peak_year}', peak_year)
                );
            } else {
                // Normal case
                html += "<b>" + ReplaceStandardStrings(
                    configStrings[prefix + 'title']
                ).replaceAll('{age}', '<span style="font-size:1.2em;">' + escapeHtml(age) + '</span>') + "</b>";
                html += '<br><br>';
                html += ReplaceStandardStrings(
                    configStrings[prefix + 'subtitle']
                ).replaceAll('{birth_decade}', '<b>' + escapeHtml(birth_decade) + '</b>');
            }

            // Add visualization chart if we have year distribution data
            if(birthDecadeData.raw_year_distribution && Object.keys(birthDecadeData.raw_year_distribution).length > 0) {
                html += '<br><div style="margin: 2em auto; max-width: 600px;">';
                var chartTitle = configStrings[prefix + 'chart_title'];
                var chartLegend = configStrings[prefix + 'chart_legend'];
                html += renderNostalgiaChart(birthDecadeData, chartTitle, chartLegend);
                html += '</div>';
            }

        } else {
            // Error case
            html += "<b>" + ReplaceStandardStrings(configStrings[prefix + 'title_error']) + "</b>";
            html += '<br><br>';
            html += ReplaceStandardStrings(configStrings[prefix + 'subtitle_error']);
        }

        html += "</div>";
    html += "</div>";

    return html;
}

/**
 * Renders the movie birth decade age prediction card
 */
function movie_birth_decade_card(birth_decade_data, functions_data) {
    return renderBirthDecadeCard(birth_decade_data, functions_data, 'movie');
}

/**
 * Renders the TV show birth decade age prediction card
 */
function show_birth_decade_card(birth_decade_data, functions_data) {
    return renderBirthDecadeCard(birth_decade_data, functions_data, 'show');
}

function renderNostalgiaChart(birth_decade_data, chartTitle, chartLegend) {
    var html = "";
    var yearDist = birth_decade_data.raw_year_distribution;

    // Convert to array and sort by year
    var dataYears = Object.keys(yearDist).map(function(year) {
        return {
            year: parseInt(year),
            percentage: yearDist[year]
        };
    }).sort(function(a, b) {
        return a.year - b.year;
    });

    if(dataYears.length === 0) return "";

    var minYear = dataYears[0].year;
    var maxYear = dataYears[dataYears.length - 1].year;

    // Fill in all intermediate years with 0% if no data
    var years = [];
    for(var y = minYear; y <= maxYear; y++) {
        var existingData = dataYears.find(function(item) { return item.year === y; });
        if(existingData) {
            years.push(existingData);
        } else {
            years.push({ year: y, percentage: 0 });
        }
    }

    // Find max percentage for scaling
    var maxPercentage = Math.max.apply(Math, years.map(function(y) { return y.percentage; }));

    // Get peak year for highlighting
    var peakYear = birth_decade_data.nostalgia_peak_year;

    html += '<div style="text-align: center; margin-bottom: 0.5em; font-size: 0.9em; opacity: 0.8;">' + escapeHtml(chartTitle) + '</div>';

    // Compact histogram container
    html += '<div style="position: relative; background: rgba(0,0,0,0.2); padding: 1em; padding-bottom: 1.5em; border-radius: 8px; height: 120px;">';

    // Create histogram bars
    html += '<div style="display: flex; align-items: flex-end; height: 100%; gap: 1px; position: relative;">';

    for(var i = 0; i < years.length; i++) {
        var year = years[i].year;
        var percentage = years[i].percentage;

        // Use logarithmic scale for visualization of raw watch data
        var barHeight;
        if(percentage === 0) {
            barHeight = 2; // Small visible bar for no data
        } else {
            // Log scale: log(x+1) to compress large values and show small values
            var logMax = Math.log(maxPercentage + 1);
            var logValue = Math.log(percentage + 1);
            barHeight = (logValue / logMax) * 100;
        }

        // Determine bar color based on position
        var barColor = 'rgba(100, 150, 200, 0.7)';
        var highlightColor = 'rgba(100, 150, 200, 1)';

        if(percentage === 0) {
            // Gray out bars with no data
            barColor = 'rgba(80, 80, 80, 0.3)';
            highlightColor = 'rgba(100, 100, 100, 0.5)';
        } else if(year === peakYear) {
            barColor = 'rgba(255, 200, 50, 0.8)';
            highlightColor = 'rgba(255, 200, 50, 1)';
        }

        html += '<div style="flex: 1; height: ' + barHeight + '%; background: ' + barColor + '; border-radius: 2px 2px 0 0; cursor: pointer; transition: all 0.2s ease; position: relative;" ';
        html += 'data-bar-color="' + barColor + '" data-highlight-color="' + highlightColor + '">';

        // Tooltip
        html += '<div class="tooltip" style="display: none; position: absolute; bottom: 100%; left: 50%; transform: translateX(-50%); background: rgba(0,0,0,0.9); color: white; padding: 6px 10px; border-radius: 6px; white-space: nowrap; font-size: 0.8em; margin-bottom: 5px; z-index: 1000; pointer-events: none;">';
        html += '<div style="font-weight: bold;">' + year + '</div>';
        if(percentage > 0) {
            html += '<div style="font-size: 0.9em; opacity: 0.9;">' + percentage.toFixed(1) + '%</div>';
        } else {
            html += '<div style="font-size: 0.9em; opacity: 0.6; font-style: italic;">No data</div>';
        }
        // Add triangle pointer
        html += '<div style="position: absolute; top: 100%; left: 50%; transform: translateX(-50%); width: 0; height: 0; border-left: 5px solid transparent; border-right: 5px solid transparent; border-top: 5px solid rgba(0,0,0,0.9);"></div>';
        html += '</div>';

        html += '</div>';
    }

    html += '</div>';

    // X-axis with year labels
    html += '<div style="display: flex; justify-content: space-between; margin-top: 8px; font-size: 0.7em; opacity: 0.6;">';
    html += '<div>' + minYear + '</div>';
    if(maxYear - minYear > 10) {
        html += '<div>' + Math.floor((minYear + maxYear) / 2) + '</div>';
    }
    html += '<div>' + maxYear + '</div>';
    html += '</div>';

    html += '</div>';

    // Legend
    html += '<div style="margin-top: 0.8em; font-size: 0.7em; opacity: 0.7; text-align: center;">';
    html += '<span style="color: rgba(255, 200, 50, 1);">● ' + escapeHtml(chartLegend) + '</span>';
    html += '</div>';

    return html;
}

function you_spent(time, category, functions_data) {
    var html = "";

    var time_str = seconds_to_time(time, false);

    if(category === 'movies') {
        html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
            html += "<div class='stats'>";

                html += ReplaceStandardStrings(functions_data.get_user_movie_stats_spent_title.replaceAll('{movie_sum_duration}', time_str));

                html += '<br><img src="assets/img/watching-tv.svg" style="margin: auto; display: block; width: 15em;">';

            html += "</div>";
        html += "</div>";
    } else if(category === 'shows') {
        html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
            
            html += ReplaceStandardStrings(functions_data.get_user_show_stats_spent_title.replaceAll('{show_sum_duration}', time_str));

            html += '<br><img src="assets/img/watching-tv.svg" style="margin: auto; display: block; width: 15em;">';

        html += "</div>";
    } else if(category === 'music') {
        html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
            html += "<div class='stats'>";
                html += ReplaceStandardStrings(functions_data.get_user_music_stats_spent_title.replaceAll('{music_sum_duration}', time_str));
                if(time > 3600) {
                    var time_min = Math.floor(time / 60);
                    html += '<br><br>';
                    html += ReplaceStandardStrings(functions_data.get_user_music_stats_spent_subtitle.replaceAll('{music_sum_minutes}', number_with_spaces(time_min)));
                }
                html += '<br><img src="assets/img/music.svg" style="margin: auto; display: block; width: 15em;">';
                html += "</div>";
        html += "</div>";
    } else {
        html += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
            html += "Unknown category.";
        html += "</div>";
    }

    return html;
}

function top_list(array, title, music, show, year, div_id) {
    var html = "";

    html += "<div class='status' id='" + div_id + "'>";
        html += "<div class='stats'>";
            html += "<div class='status-title'>" + ReplaceStandardStrings(title) + "</div>";
            html += "<div class='stats-list'>";
                for(i = 0; (i < array.length); i++) {
                    html += "<div class='item'>";

                        html += "<div class='number'>";
                            html += i+1 + ". ";
                        html += "</div>";

                        // Add poster thumbnail if enabled (skip music - posters are not downloaded for music)
                        if(!music && functions.enable_posters && hasPoster(array[i])) {
                            html += "<div class='poster-thumbnail'>";
                                html += posterImgTag(array[i].tautulli_server_hash, array[i].rating_key, array[i].thumb, {
                                    alt: "Poster", fallback: "hide-parent"
                                });
                            html += "</div>";
                        }

                        html += "<div class='movie_name'>";
							if(music === "track" || music === "album") {
								html+= escapeHtml(array[i].grandparent_title) + "<br>";
							} else if(show) {
                                html+= "<b>" + escapeHtml(array[i].grandparent_title) + "</b>";
                            }
							
                            if(!show) {

                                html += "<b>";

                                if(music === "album") {
                                    html += escapeHtml(array[i].parent_title);
                                } else if(music === "artist") {
                                    html += escapeHtml(array[i].grandparent_title);
                                } else {
                                    html += escapeHtml(array[i].title);
                                }
                            
                            }

                                html += "</b>";
                                var movie_hour = seconds_to_time(array[i].duration, true);

                                if(typeof(array[i].year) !== "undefined" && year) {
                                    html += " (" + escapeHtml(array[i].year) + ")";
                                }

                            html += "<br>" + escapeHtml(movie_hour) + "<br>" + escapeHtml(play_plays(array[i].plays));
                        html += "</div>";
                    html += "</div>";
                }
            html += "</div>";
        html += "</div>";
    html += "</div>";

    return html;
}

function top_list_names(array, title, div_id) {
    var html = "";

    html += "<div class='status' id='" + div_id + "'>";
        html += "<div class='stats'>";
            html += "<div class='status-title'>" + ReplaceStandardStrings(title) + "</div>";
            html += "<div class='stats-list'>";
            for(i = 0; i < array.length; i++) {
                if(i == 0) {
                    html += "<div class='item gold'>";
                } else if(i == 1) {
                    html += "<div class='item silver'>";
                } else if(i == 2) {
                    html += "<div class='item bronze'>";
                } else {
                    html += "<div class='item'>";
                }
                    html += "<div class='number'>";
                        html += i+1 + ". ";
                    html += "</div>";
 
                    html += "<div class='name'>";
                    
                        html += escapeHtml(array[i].user);

                        if(array[i].duration !== 0 && array[i].plays !== 0) {
                            var duration_string = seconds_to_time(array[i].duration, true);
                            html += "<br>"
                            html += escapeHtml(duration_string)

                            html += "<br>"
                            html += escapeHtml(play_plays(array[i].plays))
                        }

                    html += "</div>";

                html += "</div>";
            }
            html += "</div>";
        html += "</div>";
    html += "</div>";

    return html;
}

// Toggle names list to plays or duration
function top_list_names_sort_by(array, title, div_id, button_id, functions_data) {
    document.getElementById(div_id).outerHTML = top_list_names(array, title, div_id);

    var button_text = document.getElementById(button_id + '_text');
    if(button_text.textContent.includes(functions_data.wrapperr_sort_plays)) {
        button_text.textContent = functions_data.wrapperr_sort_duration;
    } else {
        button_text.textContent = functions_data.wrapperr_sort_plays;
    }

}

//TOP USERS
function load_users() {
    var text = "";

    text += "<div class='boks' data-color='pistach' style='height: auto !important; width: 100%; padding-bottom: 25em; padding-top: 25em; height:10em; background-color: none;'>";
        text += "<h1>" + ReplaceStandardStrings(functions.get_year_stats_title) + "</h1>";
        text += "<h2>" + ReplaceStandardStrings(functions.get_year_stats_subtitle) + "</h2>";
        text += "<p>" + ReplaceStandardStrings(functions.get_year_stats_subsubtitle) + "</p>";

        text += "<div class='boks3'>";

            if(functions.get_year_stats_leaderboard) {

                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('year_stats_year_users_button', { names: true, plays: function() { return results.year_stats.year_users.data.users_plays; }, duration: function() { return results.year_stats.year_users.data.users_duration; }, title: 'Top users', div_id: 'year_stats_year_users' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="year_stats_year_users_button" id="year_stats_year_users_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="year_stats_year_users_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list_names(results.year_stats.year_users.data.users_duration, functions.get_year_stats_leaderboard_title, 'year_stats_year_users');
                    } else {
                        text += top_list_names(results.year_stats.year_users.data.users_plays, functions.get_year_stats_leaderboard_title, 'year_stats_year_users');
                    }

                text += "</div>";

                var time_movies = seconds_to_time(results.year_stats.year_movies.data.movie_duration, false);
                var time_shows = seconds_to_time(results.year_stats.year_shows.data.show_duration, false);
                var time_artists = seconds_to_time(results.year_stats.year_music.data.music_duration, false);
				var function_sum = 0;
                var time = 0;

                text += "<div class='boks2'>";
                    text += "<div class='status' id='list3' style='padding:1em;min-width:15em;'>";
                        text += "<div class='stats'>";

                            if(functions.get_year_stats_movies && results.year_stats.year_movies.data.movie_plays > 0) {
                                text += ReplaceStandardStrings(functions.get_year_stats_movies_duration_title).replaceAll('{movie_duration_sum}', '<b>' + escapeHtml(time_movies) + '</b>');
                                text += "<br><br>";
								function_sum += 1;
                                time += results.year_stats.year_movies.data.movie_duration;
                            }

                            if(functions.get_year_stats_shows && results.year_stats.year_shows.data.show_plays > 0) {
                                text += ReplaceStandardStrings(functions.get_year_stats_shows_duration_title).replaceAll('{show_duration_sum}', '<b>' + escapeHtml(time_shows) + '</b>');
                                text += "<br><br>";
								function_sum += 1;
                                time += results.year_stats.year_shows.data.show_duration;
                            }

                            if(functions.get_year_stats_music && results.year_stats.year_music.data.music_plays > 0) {
                                text += ReplaceStandardStrings(functions.get_year_stats_music_duration_title).replaceAll('{music_duration_sum}', '<b>' + escapeHtml(time_artists) + '</b>');
                                text += "<br><br>";
								function_sum += 1;
                                time += results.year_stats.year_music.data.music_duration;
                            }

                            if(function_sum > 1) {
                                var time_all = seconds_to_time(Math.floor(time), false);
                                text += ReplaceStandardStrings(functions.get_year_stats_duration_sum_title).replaceAll('{all_duration_sum}', '<b>' + escapeHtml(time_all) + '</b>');
                            }

                            text += '<img src="assets/img/home.svg" style="margin: auto; display: block; width: 15em;">';

                        text += "</div>";
                    text += "</div>";
                text += "</div>";

            }

        text += "</div>";
        text += "<div class='boks3'>";

            if(functions.get_year_stats_movies && results.year_stats.year_movies.data.movie_plays > 0) {
                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('year_stats_year_movies_button', { plays: function() { return results.year_stats.year_movies.data.movies_plays; }, duration: function() { return results.year_stats.year_movies.data.movies_duration; }, title: 'Top movies', music: false, show: false, year: true, div_id: 'year_stats_year_movies' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="year_stats_year_movies_button" id="year_stats_year_movies_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="year_stats_year_movies_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }

                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.year_stats.year_movies.data.movies_duration, functions.get_year_stats_movies_title, false, false, true, 'year_stats_year_movies');
                    } else {
                        text += top_list(results.year_stats.year_movies.data.movies_plays, functions.get_year_stats_movies_title, false, false, true, 'year_stats_year_movies');
                    }

                text += "</div>";
            }

            if(functions.get_year_stats_shows && results.year_stats.year_shows.data.show_plays > 0) {
                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('year_stats_year_shows_button', { plays: function() { return results.year_stats.year_shows.data.shows_plays; }, duration: function() { return results.year_stats.year_shows.data.shows_duration; }, title: 'Top shows', music: false, show: true, year: false, div_id: 'year_stats_year_shows' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="year_stats_year_shows_button" id="year_stats_year_shows_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="year_stats_year_shows_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.year_stats.year_shows.data.shows_duration, functions.get_year_stats_shows_title, false, true, false, 'year_stats_year_shows');
                    } else {
                        text += top_list(results.year_stats.year_shows.data.shows_plays, functions.get_year_stats_shows_title, false, true, false, 'year_stats_year_shows');
                    }

                text += "</div>";
            }

            if(functions.get_year_stats_music && results.year_stats.year_music.data.music_plays > 0) {
                text += "<div class='boks2'>";

                    if(functions.stats_order_by_plays !== false && functions.stats_order_by_duration !== false) {
                        register_top_list_sort('year_stats_year_music_button', { plays: function() { return results.year_stats.year_music.data.artists_plays; }, duration: function() { return results.year_stats.year_music.data.artists_duration; }, title: 'Top artists', music: 'artist', show: false, year: false, div_id: 'year_stats_year_music' });
                        text += '<button class="form-control btn" style="margin: 0.5em auto; width: fit-content;" name="year_stats_year_music_button" id="year_stats_year_music_button" data-action="sort_top_list"><img src="assets/tweak.svg" class="btn_logo"><p2 id="year_stats_year_music_button_text">' + escapeHtml(functions.wrapperr_sort_plays) + '</p2></button>';
                    }
                    
                    if(functions.stats_order_by_duration !== false) {
                        text += top_list(results.year_stats.year_music.data.artists_duration, functions.get_year_stats_music_title, "artist", false, false, 'year_stats_year_music');
                    } else {
                        text += top_list(results.year_stats.year_music.data.artists_plays, functions.get_year_stats_music_title, "artist", false, false, 'year_stats_year_music');
                    }
                
                text += "</div>";
            }

        text += "</div>";
    text += "</div>";

    document.getElementById("search_results").innerHTML += text;
}

//Outro
function load_outro() {
    var text = "";

    text += "<div class='boks' data-color='charcoal' style='height: auto !important; width: 100%; padding-bottom: 15em; padding-top: 15em; height:10em; background-color:none;'>";
        text += "<div class='boks3'>";
            
            text += "<div class='boks2' style='margin: auto 0;'>";
                text += '<img src="assets/img/new-years.svg" style="width:100%; ">';
            text += "</div>";

            text += "<div class='boks2' style='margin: auto 0;'>";
                text += "<h1>" + ReplaceStandardStrings(functions.stats_outro_title) + "</h1>";
                text += "<h2>" + ReplaceStandardStrings(functions.stats_outro_subtitle) + "</h2>";
            text += "</div>";
        
        text += "</div>";
        text += "<div class='boks3'>";

            text += "<div class='boks2' style='margin-top:5em;'>";
                
            if(!link_mode && functions.create_share_links) {

                text += "<div class='form-group' id='share_wrapped_div' style=''>";
                    text += "<button class='form-control btn' name='share_wrapped_button' id='share_wrapped_button' data-action='create_wrapped_link'>";
                        text += "<img src='assets/share.svg' class='btn_logo'>";
                        text += "<p2 id='share_wrapped_button_text'>Share wrapped page</p2>";
                    text += "</button>";
                text += "</div>";

                text += "<div class='form-group' id='share_wrapped_results_title_div' style='margin: 0; display: none;'>";
                    text += "<p style='margin: 0'>Shareable link (valid for 7 days):</p>";
                text += "</div>";

                text += "<div class='form-group' id='share_wrapped_results_div' style='display: none; flex-direction: row; flex-wrap: wrap; align-content: flex-start; justify-content: center; align-items: flex-start; border-radius: 6px; margin: 0 0 0.5em 0; padding: 0.5em;'>";
                        text += "<div class='form-control btn' id='share_wrapped_delete_button' style='background-color: var(--white); cursor: default;'>";
                            text += "<span id='share_wrapped_results_url' class='share_wrapped_url' style=''></span>";
                            text += "<img id='share_wrapped_copy' src='assets/share.svg' style='' title='Click to copy the URL' data-action='copy_link_user'>";

                            if(functions.plex_auth) {
                                text += "<img id='share_wrapped_delete' src='assets/trash.svg' style='' title='Click to delete this URL' data-action='delete_new_link_user'>";
                            }

                            text += "</div>";
                text += "</div>";

            }
                
                var url_home = window.location.href.split('?')[0];

                text += "<div class='form-group' id='return_home_div' style=''>";
                    text += `<button class='form-control btn' name='return_home_button' id='return_home_button' data-action='go_to' data-href='` + escapeHtml(url_home) + `'>`;
                        text += "<img src='assets/restart.svg' class='btn_logo'>";
                        text += "<p2 id='return_home_text'>Return</p2>";
                    text += "</button>";
                text += "</div>";

            text += "</div>";

        text += "</div>";
    text += "</div>";

    document.getElementById("search_results").innerHTML += text;
}

function create_wrapped_link() {

    document.getElementById("share_wrapped_button").disabled = true;
    document.getElementById("share_wrapped_button").style.opacity = '0.5';

    // The server builds the shared statistics again and adds its own page
    // text, so only the user is sent.
    wrapped_form = {
                        "data" : {
                            "user" : {
                                "id" : results.user.id,
                                "name" : results.user.name
                            }
                        }
                    };

    var wrapped_data = JSON.stringify(wrapped_form);

    // Debug lines
    // console.log(wrapped_data);
    // return;
    
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
    if (this.readyState == 4) {
        try {
            var result= JSON.parse(this.responseText);
        } catch(error) {
            alert("API response can't be parsed.");
            console.log('Error: ' + error);
            console.log(this.responseText);
            document.getElementById("share_wrapped_button").disabled = false;
            document.getElementById("share_wrapped_button").style.opacity = '1';
            return;
        }

        if(result.error) {
            alert(result.error);
            document.getElementById("share_wrapped_button").disabled = false;
            document.getElementById("share_wrapped_button").style.opacity = '1';

        } else {
            document.getElementById('share_wrapped_results_url').textContent = window.location.href.split('?')[0] + '?hash=' + result.data;
            document.getElementById('share_wrapped_results_title_div').style.display = 'block';
            document.getElementById('share_wrapped_results_div').style.display = 'flex';

            document.getElementById("share_wrapped_button").disabled = true;
            document.getElementById("share_wrapped_button").style.opacity = '0.5';
        }
    }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "create/share-link");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(wrapped_data);
}

//Converting seconds to time in string
var seconds_in_day = 86400;
var seconds_in_hour = 3600;
var seconds_in_minute = 60;

function seconds_to_time(seconds, comma) {

    if(seconds >= seconds_in_day) {
        var time = seconds_to_days(seconds, comma, functions);
    } else if(seconds >= seconds_in_hour) {
        var time = seconds_to_hours(seconds, comma, functions);
    } else if(seconds >= seconds_in_minute) {
        var time = seconds_to_minutes(seconds, comma, functions);
    } else {
        var time = seconds_to_seconds(seconds, functions);
    }

    return time;
}

function copy_link_user() {

    /* Get the text field */
    var copyText = document.getElementById("share_wrapped_results_url").textContent

    /* Copy the text inside the text field */
    navigator.clipboard.writeText(copyText)

    alert("URL copied to clipboard.")

}

function delete_new_link_user() {

    if(!confirm('Are you sure you want to delete this link?')) {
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
            }
            
            if(!result.error) {
                document.getElementById('share_wrapped_results_url').textContent = "";
                document.getElementById('share_wrapped_results_title_div').style.display = 'none';
                document.getElementById('share_wrapped_results_div').style.display = 'none';

                document.getElementById("share_wrapped_button").disabled = false;
                document.getElementById("share_wrapped_button").style.opacity = '1';
            } else {
                console.log(result.error);
            }

        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "delete/user-share-link");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(cookie_data);
    return;
}

// Change the background color to match the stats section in view.
function update_background_color() {
    if(!loaded) {
        return;
    }

    // Change 33% earlier than the scroll position so the colour is there when
    // the section arrives.
    var scroll = window.scrollY + (window.innerHeight / 3);
    var body = document.body;

    document.querySelectorAll('.boks').forEach(function(panel) {
        var top = panel.offsetTop;
        if(top <= scroll && top + panel.offsetHeight > scroll) {
            Array.prototype.slice.call(body.classList).forEach(function(name) {
                if(name.indexOf('color-') === 0) {
                    body.classList.remove(name);
                }
            });
            body.classList.add('color-' + panel.getAttribute('data-color'));
        }
    });
}

window.addEventListener('scroll', update_background_color);

// Hovering a bar of the decade chart highlights it and shows its tooltip.
function decade_bar_hover(event, entering) {
    var bar = event.target.closest('[data-highlight-color]');
    if(!bar || bar.contains(event.relatedTarget)) {
        return;
    }
    bar.style.background = bar.getAttribute(entering ? 'data-highlight-color' : 'data-bar-color');
    bar.style.transform = entering ? 'scaleY(1.1)' : 'scaleY(1)';
    var tooltip = bar.querySelector('.tooltip');
    if(tooltip) {
        tooltip.style.display = entering ? 'block' : 'none';
    }
}

document.addEventListener('mouseover', function(event) { decade_bar_hover(event, true); });
document.addEventListener('mouseout', function(event) { decade_bar_hover(event, false); });

// Poster images that fail to load are retried (error events do not bubble,
// so this listens in the capture phase).
document.addEventListener('error', function(event) {
    var img = event.target;
    if(img && img.tagName === 'IMG' && img.hasAttribute('data-poster-hash')) {
        handlePosterError(img);
    }
}, true);

registerActions({
    sort_top_list: function(button) { sort_top_list(button); },
    create_wrapped_link: function() { create_wrapped_link(); },
    copy_link_user: function() { copy_link_user(); },
    delete_new_link_user: function() { delete_new_link_user(); }
});

  // Returns HTML: the text and every value placed into it are escaped.
  function ReplaceStandardStrings(string) {

    var currentTime = new Date()

    string = escapeHtml(string)

    try {
        string = string.replaceAll('{track_count}', number_with_spaces(results.user.user_music.data.track_plays))
    } catch (e) {
        console.log('{track_count} replace failed')
    }

    try {
        string = string.replaceAll('{movie_count}', number_with_spaces(results.user.user_movies.data.movie_plays))
    } catch (e) {
        console.log('{movie_count} replace failed')
    }

    try {
        string = string.replaceAll('{show_count}', number_with_spaces(results.user.user_shows.data.show_plays))
    } catch (e) {
        console.log('{show_count} replace failed')
    }

    try {
        var username = results.user.name
        if(results.user.friendlyname !== "") {
            username = results.user.friendlyname
        }
        string = string.replaceAll('{user}', escapeHtml(username))
    } catch (e) {
        console.log('{user} replace failed')
    }

    try {
        string = string.replaceAll('{username}', escapeHtml(results.user.name))
    } catch (e) {
        console.log('{username} replace failed')
    }

    try {
        string = string.replaceAll('{user_id}', escapeHtml(results.user.id))
    } catch (e) {
        console.log('{user_id} replace failed')
    }

    try {
        string = string.replaceAll('{wrapperr_version}', escapeHtml(wrapperr_version))
    } catch (e) {
        console.log('{wrapperr_version} replace failed')
    }

    try {
        string = string.replaceAll('{application_name}', escapeHtml(application_name))
    } catch (e) {
        console.log('{application_name} replace failed')
    }

    try {
        const splits = results.date.split('-');
        string = string.replaceAll('{current_year}', escapeHtml(splits[0]))
    } catch (e) {
        console.log('{current_year} replace failed')
    }

    try {
        string = string.replaceAll('{current_date}', escapeHtml(results.date))
    } catch (e) {
        console.log('{current_date} replace failed')
    }

    return string

  }

