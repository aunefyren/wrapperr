function loadAdminPage() {

    var html = adminPageHeaderHtml();

    html += `
        <form id='stats_form' class='form' action="" method="post">

            <div class='form-group newline'>
                <h3>
                    Wrapperr log file
                </h3>

                <p id='log_result_text'>
                </p>

            </div>

            <div id="cache">
                <div id="log_results" class="table-scroll">
                    <table class='data-table log-table'>
                        <thead>
                            <tr>
                                <th>Date</th>
                                <th>Time</th>
                                <th>Message</th>
                            </tr>
                        </thead>
                        <tbody id="log_results_body"></tbody>
                    </table>
                </div>
            </div>

            <div class="form-group newline">
                ` + buttonHtml({label: "Refresh", icon: "synchronize.svg", id: "log_button", action: "get_log", disabled: true}) + `
            </div>

            ` + adminFormMessageHtml('log_message') + `

        </form>
    `;

    document.getElementById("setup").innerHTML = html;
    get_log();

}

function get_log() {

    document.getElementById("log_button").disabled = true;

    log_data_form = {};
    var log_data_data = JSON.stringify(log_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('log_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                document.getElementById("log_button").disabled = false;
                return;
            }

            if(result.error) {
                document.getElementById("log_button").disabled = false;
                showFormMessage('log_message', result.error, 'error');
            } else {
                document.getElementById("log_button").disabled = false;
                log_form(result.data, result.limit);
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/log", );
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(log_data_data);
    return;
}

function log_form(log_lines_array, limit) {

    var log_results_body = document.getElementById('log_results_body');
    log_results_body.innerHTML = "";

    // Log lines can contain text from unauthenticated requests, so they are
    // inserted with textContent and never parsed as HTML.
    log_lines_array = log_lines_array || [];
    for(var index = 0; index < log_lines_array.length; index++) {
        var tablerow = document.createElement('tr');

        var cells = [log_lines_array[index].date, log_lines_array[index].time, log_lines_array[index].message];
        for(var cell_index = 0; cell_index < cells.length; cell_index++) {
            var cell = document.createElement('td');
            cell.textContent = cells[cell_index];
            if(cell_index === 2) {
                cell.className = 'cell-text';
            }
            tablerow.appendChild(cell);
        }

        log_results_body.appendChild(tablerow);
    }

    document.getElementById('log_result_text').textContent = 'Retrieved last ' + limit + ' lines.';

    var log_results = document.getElementById("log_results");
    log_results.scrollTop = log_results.scrollHeight;
}

registerActions({
    get_log: function() { get_log(); }
});
