function loadAdminPage() {

    var html = adminPageHeaderHtml();

    var min_day_length = 1;
    if(tautulli.length > 1) {
        min_day_length = tautulli.length + 1 
    }

    html += `
        
		<div class='form-group newline'>
			<h3>Cache Tautulli data</h3>

			<p class="form-note">Download the wrapped period from Tautulli now, so users don't have to wait for it.</p>

			<div class="caching-desc" id="caching_desc" hidden>
				<p>Each day in the wrapped period is a separate request to Tautulli, so a long period can take several minutes to load the first time.</p>
				<p>Caching here does that work up front. Afterwards only new days are downloaded when someone unwraps.</p>
				<p>The cache is saved every time the number of days below has been downloaded. With 50, it is saved after every 50 days.</p>
			</div>

			<div class="form-group newline">
				` + buttonHtml({label: "How caching works", icon: "about.svg", id: "caching_info_button", action: "toggle_hidden_form", type: "button", controls: "caching_desc", data: {target: "caching_desc"}}) + `
			</div>
		</div>
			
		<form id='stats_form' class='form' data-submit='cache_initiate' action="" method="post">

            <div class='form-group newline'>

                <label for="days" title="The cache is saved to disk every time this many days have been downloaded.">Save the cache every (days):</label>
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

    var tablerow = `
    <tr>
        <td>` + time + `</td>
        <td class='cell-text` + (state ? ` cache-line-` + state : ``) + `'>` + escapeHtml(log_message) + `</td>
    </tr>
    `;

    document.getElementById('cache_results_body').innerHTML += tablerow

}

function cache_initiate() {

    var days = parseInt(document.getElementById('days').value);

    var html = `
        <div class='form-group newline'>
            <div class='form-group newline'>
                <img id="loading_icon" class="spinner" src="${root}/assets/loading.gif" alt="Caching...">
            </div>

            <h3>Caching log:</h3>

            <div id="cache_results" class="table-scroll">
                <table class='data-table cacher-table'>
                    <thead>
                        <tr>
                            <th>Time</th>
                            <th>Message</th>
                        </tr>
                    </thead>
                    <tbody id="cache_results_body"></tbody>
                </table>
            </div>
        </div>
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
		document.getElementById('loading_icon').hidden = true;
        document.getElementById("cache_button").disabled = false;
    }
	
	if(complete) {
		add_to_cache_log('Finished caching request.', 'success');
		document.getElementById('loading_icon').hidden = true;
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
