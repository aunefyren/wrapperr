function loadAdminPage() {

    var html = adminPageHeaderHtml();

    var min_day_length = 1;
    if(tautulli.length > 1) {
        min_day_length = tautulli.length + 1 
    }

    html += `
        
		<div class='form-group newline'>
			<h3>
				Caching Tautulli data for later use to prevent long load times.
			</h3>

			<div class="form_hidden" id="caching_desc">
				<p>
					When you configured a wrapped period, you set the number of days to process. Each unique day in that period is a new API request to Tautulli, which holds the data which needs processing. 
					<br>
					<br>
					Wrapperr can cache data from Tautulli to decrease load times, but it needs to be loaded once. If the time frame is long this can take several minutes. Instead of loading your own stats, you can perform caching here. Afterward, everything is cached and saved. Only additional/new data is downloaded on future Wrapperr usage.
					<br>
					<br>
					The loop used on this page ensures the cache is saved after a certain amount of days are downloaded. If the value below is set to 50, it will save the cache for every 50 days downloaded.
					<br>
					<br>
				</p>
			</div>

			<div class="form-group newline">
				` + buttonHtml({label: "Info", icon: "about.svg", id: "caching_info_button", action: "toggle_hidden_form", data: {target: "caching_desc"}}) + `
			</div>
		</div>
			
		<form id='stats_form' class='form' data-submit='cache_initiate' action="" method="post">

            <div class='form-group newline'>

                <label for="days" title="">Days between safety-save of cache:</label>
                <input type="number" class='form-control' name="days" id="days" min='` + min_day_length + `' value='50' autocomplete="off" required />

            </div>

            <div class="form-group newline">
                ` + buttonHtml({label: "Cache", icon: "download.svg", id: "cache_button", type: "submit"}) + `
            </div>

            ` + adminFormMessageHtml('cache_message') + `

            <div id="cache"></div>

        </form>
    `;

    document.getElementById("setup").innerHTML = html;
}

// add_to_cache_log adds a line to the caching log. state: "error", "success"
// or "" for a plain line.
function add_to_cache_log(log_message, state) {
    var today = new Date();
    var time = pad_number(today.getHours(), 2) + ":" + pad_number(today.getMinutes(), 2) + ":" + pad_number(today.getSeconds(), 2);

    var lineClass = state ? " class='cache-line-" + state + "'" : "";

    var tablerow = `
    <tr>
        <td>` + time + `</td>
        <td` + lineClass + `>` + escapeHtml(log_message) + `</td>
    </tr>
    `;

    document.getElementById('cache_results_body').innerHTML += tablerow

}

function cache_initiate() {

    var days = parseInt(document.getElementById('days').value);

    var html = `
        <form id='stats_form' class='form' action="" method="post">

            <div class='form-group newline'>
                <img id="loading_icon" class="spinner" src="${root}/assets/loading.gif" alt="Caching...">
            </div>

            <h3>Caching log:</h3>

            <div id="cache_results" class="table-scroll">
                <table class='data-table cacher-table'>
                    <tbody id="cache_results_body">
                        <tr>
                            <th>Time</th>
                            <th>Message</th>
                        </tr>
                    </tbody>
                </table>
            </div>


        </form>
        `;

    document.getElementById('cache').innerHTML = html;
	
    add_to_cache_log('Creating new cache request. Maximum ' + days + ' days.')

    get_stats(days);
}

function cache_log(days, result, complete) {

    if(result) {
        add_to_cache_log('Completed caching with a maximum of ' + days + ' days.', '');
    } else {
        add_to_cache_log('Error caching ' + days + ' days. Stopping.', 'error');
		document.getElementById('loading_icon').style.display = "none";
        document.getElementById("cache_button").disabled = false;
    }
	
	if(complete) {
		add_to_cache_log('Finished caching request.', 'success');
		document.getElementById('loading_icon').style.display = "none";
        document.getElementById("cache_button").disabled = false;
	} else {
		add_to_cache_log('Requesting new cache from Wrapperr. Maximum ' + days + ' days.', '');
	}

    var cache_results = document.getElementById("cache_results");
    cache_results.scrollTop = cache_results.scrollHeight;
}

function get_stats(days) {

    document.getElementById("cache_button").disabled = true;

    stats_form = {
						"caching" : true,
						"cache_limit" : days
                   };

    var stats_data = JSON.stringify(stats_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                cache_log(days, false, true);
                showFormMessage('cache_message', 'The server\'s reply could not be read. Try again, or cache fewer days at a time.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                document.getElementById("cache_button").disabled = false;
                return;
            }

            if(result.error) {
                showFormMessage('cache_message', result.error, 'error');
                cache_log(days, false, true);
            } else {
                if(!result.data) {
                    cache_log(days, true, result.data);
                    get_stats(days);
                } else {
                    cache_log(days, true, result.data);
                }
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/cache-statistics", );
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(stats_data);
    return;
}

registerActions({
    cache_initiate: function() { cache_initiate(); }
});
