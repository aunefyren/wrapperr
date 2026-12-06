// Shared state for the admin pages. These used to be inline <script> blocks
// in every admin page; the Content-Security-Policy only allows script files.
var root = ""
var api_url = window.location.origin + "/api/";

var first_time = false;

var wrapperr_version = '';
var tautulli_apikey = [];

var password = '';
var username = '';

var timezone = '';
var plex_auth = '';
var basic_auth = '';
var trusted_proxies = '';
var use_cache = '';
var use_logs = '';
var wrapperr_front_page_title = '';
var wrapperr_front_page_subtitle = '';
var wrapperr_front_page_search_title = '';
var stats_intro_title = '';
var stats_intro_subtitle = '';
var stats_outro_title = '';
var stats_outro_subtitle = '';
var stats_order_by_plays = '';
var stats_order_by_duration = '';
var stats_top_list_length = 0;
var enable_posters = false;
var poster_cache_max_age_days = 30;

var client_id = '';
var wrapperr_root = '';
var winter_theme = false;
var application_name_str = '';
var application_url_str = '';

var wrapped_start = '';
var wrapped_end = '';
var create_share_links = '';
var obfuscate_other_users = 'obfuscate';
var wrapped_dynamic = false;
var wrapped_dynamic_days = 0;

var get_user_movie_stats = '';
var get_user_movie_stats_title = '';
var get_user_movie_stats_subtitle = '';
var get_user_movie_stats_subsubtitle = '';
var get_user_movie_stats_subtitle_one = '';
var get_user_movie_stats_subsubtitle_one = '';
var get_user_movie_stats_subtitle_none = '';
var get_user_movie_stats_subsubtitle_none = '';
var get_user_movie_stats_top_movie = '';
var get_user_movie_stats_top_movie_plural = '';
var get_user_movie_stats_movie_completion_title = '';
var get_user_movie_stats_movie_completion_title_plural = '';
var get_user_movie_stats_movie_completion_subtitle = '';
var get_user_movie_stats_pause_title = '';
var get_user_movie_stats_pause_subtitle = '';
var get_user_movie_stats_pause_title_one = '';
var get_user_movie_stats_pause_subtitle_one = '';
var get_user_movie_stats_pause_title_none = '';
var get_user_movie_stats_pause_subtitle_none = '';
var get_user_movie_stats_oldest_title = '';
var get_user_movie_stats_oldest_subtitle = '';
var get_user_movie_stats_oldest_subtitle_pre_1950 = '';
var get_user_movie_stats_oldest_subtitle_pre_1975 = '';
var get_user_movie_stats_oldest_subtitle_pre_2000 = '';
var get_user_movie_stats_spent_title = '';
var get_user_movie_stats_birth_decade = '';
var get_user_movie_stats_birth_decade_title = '';
var get_user_movie_stats_birth_decade_subtitle = '';
var get_user_movie_stats_birth_decade_title_recent = '';
var get_user_movie_stats_birth_decade_subtitle_recent = '';
var get_user_movie_stats_birth_decade_title_ancient = '';
var get_user_movie_stats_birth_decade_subtitle_ancient = '';
var get_user_movie_stats_birth_decade_title_error = '';
var get_user_movie_stats_birth_decade_subtitle_error = '';
var get_user_movie_stats_birth_decade_chart_title = '';
var get_user_movie_stats_birth_decade_chart_legend = '';

var get_user_show_stats = '';
var get_user_show_stats_buddy = '';
var get_user_show_stats_birth_decade = '';
var get_user_show_stats_title = '';
var get_user_show_stats_subtitle = '';
var get_user_show_stats_subsubtitle = '';
var get_user_show_stats_subtitle_one = '';
var get_user_show_stats_subsubtitle_one = '';
var get_user_show_stats_subtitle_none = '';
var get_user_show_stats_subsubtitle_none = '';
var get_user_show_stats_top_show = '';
var get_user_show_stats_top_show_plural = '';
var get_user_show_stats_spent_title = '';
var get_user_show_stats_most_played_title = '';
var get_user_show_stats_most_played_subtitle = '';
var get_user_show_stats_buddy_title = '';
var get_user_show_stats_buddy_subtitle = '';
var get_user_show_stats_buddy_title_none = '';
var get_user_show_stats_buddy_subtitle_none = '';
var get_user_show_stats_birth_decade_title = '';
var get_user_show_stats_birth_decade_subtitle = '';
var get_user_show_stats_birth_decade_title_recent = '';
var get_user_show_stats_birth_decade_subtitle_recent = '';
var get_user_show_stats_birth_decade_title_ancient = '';
var get_user_show_stats_birth_decade_subtitle_ancient = '';
var get_user_show_stats_birth_decade_title_error = '';
var get_user_show_stats_birth_decade_subtitle_error = '';
var get_user_show_stats_birth_decade_chart_title = '';
var get_user_show_stats_birth_decade_chart_legend = '';

var get_user_music_stats = '';
var get_user_music_stats_title = '';
var get_user_music_stats_subtitle = '';
var get_user_music_stats_subsubtitle = '';
var get_user_music_stats_subtitle_one = '';
var get_user_music_stats_subsubtitle_one = '';
var get_user_music_stats_subtitle_none = '';
var get_user_music_stats_subsubtitle_none = '';
var get_user_music_stats_top_track = '';
var get_user_music_stats_top_track_plural = '';
var get_user_music_stats_top_album_plural = '';
var get_user_music_stats_top_artist_plural = '';
var get_user_music_stats_spent_title = '';
var get_user_music_stats_spent_subtitle = '';
var get_user_music_stats_oldest_album_title = '';
var get_user_music_stats_oldest_album_subtitle = '';

var get_year_stats_title = '';
var get_year_stats_subtitle = '';
var get_year_stats_subsubtitle = '';
var get_year_stats_movies = '';
var get_year_stats_movies_title = '';
var get_year_stats_movies_duration_title = '';
var get_year_stats_shows = '';
var get_year_stats_shows_title = '';
var get_year_stats_shows_duration_title = '';
var get_year_stats_music = '';
var get_year_stats_music_title = '';
var get_year_stats_music_duration_title = '';
var get_year_stats_leaderboard = '';
var get_year_stats_leaderboard_number = false;
var get_year_stats_leaderboard_title = '';
var get_year_stats_duration_sum_title = '';

var wrapperr_and = '';
var wrapperr_play = '';
var wrapperr_play_plural = '';
var wrapperr_day = '';
var wrapperr_day_plural = '';
var wrapperr_hour = '';
var wrapperr_hour_plural = '';
var wrapperr_minute = '';
var wrapperr_minute_plural = '';
var wrapperr_second = '';
var wrapperr_second_plural = '';
var wrapperr_sort_plays = '';
var wrapperr_sort_duration = '';
// Public-page wording, keyed like pageTextDefaults (functions.js)
var page_text = {};

document.addEventListener('DOMContentLoaded', function() {

    get_wrapper_version();

});
