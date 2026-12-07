function loadAdminPage() {
    var html = `
        <div id="myModal" class="modal" hidden>
            <div class="modal-content">
                <button type="button" class="close" data-action="closeModal" aria-label="Close">&times;</button>
                <div id="modal-content-real"></div>
            </div>
        </div>
    `;

    html += adminPageHeaderHtml();

    html += '<div class="form-group newline">';
    html += buttonHtml({label: "Sync with Tautulli", icon: "synchronize.svg", id: "tautulliSyncButton", action: "syncTautulli", type: "submit"});
    html += '</div>';

    html += adminFormMessageHtml('users_message');

    html += `
        <div class='form-group newline'>
            <h3>
                Wrapperr users
            </h3>
        </div>

        <div class="table-scroll table-scroll-tall">
            <table class="data-table data-table-centered users-table">
                <thead>
                    <tr>
                        <th>ID</th>
                        <th>Username</th>
                        <th>Friendly name</th>
                        <th>Email</th>
                        <th>Active</th>
                        <th>Tautulli servers</th>
                        <th>Ignore user</th>
                        <th>History</th>
                        <th>View as user</th>
                    </tr>
                </thead>
                <tbody id="users-module"></tbody>
            </table>
        </div>
    `;

    document.getElementById("setup").innerHTML = html;
    getUsers();
}

function getUsers() {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('users_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                return;
            }

            if(result.error) {
                showFormMessage('users_message', result.error, 'error');
            } else {
                placeUsers(result.data);
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/users");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function placeUsers(usersArray) {
    var rows = "";

    usersArray.forEach(user => {
        // User names, emails and server names come from Tautulli and Plex, so
        // they are escaped. The ID is forced to a number for the handlers below.
        var userId = Number(user.user_id);

        // An em dash marks "nothing here" so empty cells don't look broken.
        var historyButton = "&mdash;";
        if(user.wrappings.length > 0) {
            historyButton = iconButtonHtml({icon: "document.svg", title: "Show when this user unwrapped", action: "getHistory", data: {userId: userId}});
        }

        var wrappedButton = "&mdash;";
        if(user.user_active) {
            wrappedButton = iconButtonHtml({icon: "gift_icon.svg", title: "View the wrapped page as this user", action: "viewUserWrapped", id: "wrappedButton_" + userId, data: {userId: userId}});
        }

        var activeClass = user.user_active ? "user-active-true" : "user-active-false";
        var activeText = user.user_active ? "Active" : "Inactive";

        var servers = "";
        user.user_tautulli_servers.forEach(server => {
            servers += `<div class="tautulli-server-badge" title="${escapeHtml(server)}">${escapeHtml(server)}</div>`;
        });

        var ignoredChecked = user.user_ignore ? "checked" : "";

        rows += `
            <tr>
                <td>${escapeHtml(user.user_id)}</td>
                <td>${escapeHtml(user.user_name)}</td>
                <td>${escapeHtml(user.user_friendly_name)}</td>
                <td>${user.user_email ? escapeHtml(user.user_email) : "&mdash;"}</td>
                <td><div class="${activeClass}">${activeText}</div></td>
                <td>${servers}</td>
                <td><input type="checkbox" id="ignore_user_check_${userId}" name="ignore_user_check_${userId}" aria-label="Ignore user ${escapeHtml(user.user_name)}" data-action="toggleUserIgnore" data-user-id="${userId}" data-ignore="${user.user_ignore === true}" ${ignoredChecked}></td>
                <td>${historyButton}</td>
                <td>${wrappedButton}</td>
            </tr>
        `;
    });

    document.getElementById("users-module").innerHTML = rows;
}

function getHistory(userId) {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('users_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                return;
            }

            if(result.error) {
                showFormMessage('users_message', result.error, 'error');
            } else {
                placeHistory(result.data);
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/users/" + userId);
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function placeHistory(userObject) {
    var rows = "";
    userObject.wrappings.forEach(entry => {
        var date = new Date(entry.entry_date);
        rows += `
            <tr>
                <td>${escapeHtml(date.toLocaleString())}</td>
                <td>${escapeHtml(entry.entry_ip)}</td>
            </tr>
        `;
    });

    document.getElementById("modal-content-real").innerHTML = `
        <h3>Unwrap history: ${escapeHtml(userObject.user_name)}</h3>
        <div class="table-scroll">
            <table class="data-table data-table-centered">
                <thead>
                    <tr>
                        <th>Date</th>
                        <th>IP address</th>
                    </tr>
                </thead>
                <tbody>${rows}</tbody>
            </table>
        </div>
    `;
    document.getElementById("myModal").hidden = false;
}

function closeModal() {
    document.getElementById("myModal").hidden = true;
    document.getElementById("modal-content-real").innerHTML = "";
}

function syncTautulli() {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('users_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                return;
            }

            if(result.error) {
                showFormMessage('users_message', result.error, 'error');
            } else {
                placeUsers(result.data);
                showFormMessage('users_message', result.message, 'success');
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "sync/users");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

function toggleUserIgnore(userId, currentIgnoreValue) {
    if(!confirm("Are you sure? The cache will be deleted for it to take effect.")) {
        document.getElementById("ignore_user_check_" + userId).checked = currentIgnoreValue;
        return;
    }

    var ignoreValue = !currentIgnoreValue
    data_form = {
        "user_ignore": ignoreValue
    };

    var data_obj = JSON.stringify(data_form);

    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
			try {
                var result= JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('users_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                return;
            }

            if(result.error) {
                document.getElementById("ignore_user_check_" + userId).checked = currentIgnoreValue;
                showFormMessage('users_message', result.error, 'error');
            }
        }
        
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/users/" + userId + "/ignore");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(data_obj);
    return;
}

function viewUserWrapped(userId) {
    // Fetch wrapped statistics first
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4) {
            try {
                var result = JSON.parse(this.responseText);
            } catch(error) {
                showFormMessage('users_message', 'Failed to parse API response.', 'error');
                console.log('Failed to parse API response. Error: ' + this.responseText);
                return;
            }

            if(result.error) {
                showFormMessage('users_message', result.error, 'error');
            } else {
                // Store the wrapped data in sessionStorage with a unique key
                var dataKey = 'viewWrappedAsUser_' + Date.now() + '_' + userId;
                sessionStorage.setItem(dataKey, JSON.stringify(result));
                
                // Open frontpage in new window with the data key as query parameter
                var baseUrl = window.location.origin + (root || '');
                var wrappedUrl = baseUrl + '/?viewWrappedAsUser=' + dataKey;
                window.open(wrappedUrl, '_blank');
            }
        }
    };
    xhttp.withCredentials = true;
    xhttp.open("post", api_url + "get/users/" + userId + "/statistics");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send();
    return;
}

registerActions({
    closeModal: function() { closeModal(); },
    syncTautulli: function() { syncTautulli(); },
    getHistory: function(element) { getHistory(Number(element.getAttribute("data-user-id"))); },
    viewUserWrapped: function(element) { viewUserWrapped(Number(element.getAttribute("data-user-id"))); },
    toggleUserIgnore: function(element) {
        toggleUserIgnore(element.getAttribute("data-user-id"), element.getAttribute("data-ignore") === "true");
    }
});
