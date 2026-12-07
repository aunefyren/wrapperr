// Sessions live in HttpOnly cookies that the server sets on login and sends
// back with every same-origin request, so page scripts never handle the token.
// end_session asks the server to clear one: "admin" or "user".
function end_session(session, done) {
    var xhttp = new XMLHttpRequest();
    xhttp.onreadystatechange = function() {
        if (this.readyState == 4 && done) {
            done();
        }
    };
    xhttp.open("post", api_url + "logout");
    xhttp.setRequestHeader("Content-Type", "application/json;charset=UTF-8");
    xhttp.send(JSON.stringify({"session": session}));
}

function makeRequest (method, url, data) {
    return new Promise(function (resolve, reject) {
    var xhr = new XMLHttpRequest();
    xhr.open(method, url);
    xhr.onload = function () {
      if (this.status >= 200 && this.status < 300) {
        resolve(xhr.response);
      } else {
        reject({
          status: this.status,
          statusText: xhr.statusText
        });
      }
    };
    xhr.onerror = function () {
      reject({
        status: this.status,
        statusText: xhr.statusText
      });
    };
    if(method=="POST" && data){
        xhr.send(data);
    }else{
        xhr.send();
    }
    });
}

function seconds_to_days(seconds, comma, function_setting) {
    var day = Math.floor(seconds / seconds_in_day);
    var rest = Math.floor(seconds % seconds_in_day);

    var hour = Math.floor(rest / seconds_in_hour);
    rest = Math.floor(rest % seconds_in_hour);

    var minute = Math.floor(rest / seconds_in_minute);
    rest = Math.floor(rest % seconds_in_minute);

    var day_string = '';
    var hour_string = '';
    var minute_string = '';

    if(day == 1) {
        day_string += day + ' ' + function_setting.wrapperr_day;
    } else {
        day_string += day + ' ' + function_setting.wrapperr_day_plural;
    }

    if(hour == 1) {
        hour_string += hour + ' ' + function_setting.wrapperr_hour;
    } else {
        hour_string += hour + ' ' + function_setting.wrapperr_hour_plural;
    }

    if(minute == 1) {
        minute_string += minute + ' ' + function_setting.wrapperr_minute;
    } else {
        minute_string += minute + ' ' + function_setting.wrapperr_minute_plural;;
    }

    if(hour >= 1) {
        if(minute >= 1) {
            if(comma) {
                return day_string + ', ' + hour_string + ', ' + minute_string;
            } else {
                return day_string + ', ' + hour_string + ' ' + function_setting.wrapperr_and + ' ' + minute_string;
            }
        } else {
            if(comma) {
                return day_string + ', ' + hour_string;
            } else {
                return day_string + ' ' + function_setting.wrapperr_and + ' ' + hour_string;
            }
        }
    } else {
        return day_string;
    }
}

function seconds_to_hours(seconds, comma, function_setting) {
    var hour = Math.floor(seconds / seconds_in_hour);
    var rest = Math.floor(seconds % seconds_in_hour);

    var minute = Math.floor(rest / seconds_in_minute);
    rest = Math.floor(rest % seconds_in_minute);

    var hour_string = '';
    var minute_string = '';

    if(hour == 1) {
        hour_string += hour + ' ' + function_setting.wrapperr_hour;
    } else {
        hour_string += hour + ' ' + function_setting.wrapperr_hour_plural;
    }

    if(minute == 1) {
        minute_string += minute + ' ' + function_setting.wrapperr_minute;
    } else {
        minute_string += minute + ' ' + function_setting.wrapperr_minute_plural;
    }

    if(minute >= 1) {
        if(comma) {
            return hour_string + ', ' + minute_string;
        } else {
            return hour_string + ' ' + function_setting.wrapperr_and + ' ' + minute_string;
        }
    } else {
        return hour_string;
    }
}

function seconds_to_minutes(seconds, comma, function_setting) {
    seconds = parseInt(seconds);

    var minute = Math.floor(seconds / seconds_in_minute);
    var rest = Math.floor(seconds % seconds_in_minute);

    var minute_string = '';
    var second_string = '';

    if(minute == 1) {
        minute_string += minute + ' ' + function_setting.wrapperr_minute;
    } else {
        minute_string += minute + ' ' + function_setting.wrapperr_minute_plural;
    }

    if(seconds == 1) {
        second_string += rest + ' ' + function_setting.wrapperr_second;
    } else {
        second_string += rest + ' ' + function_setting.wrapperr_second_plural;
    }
    
    if(rest >= 1) {
        if(comma) {
            return minute_string + ', ' + second_string;
        } else {
            return minute_string + ' ' + function_setting.wrapperr_and + ' ' + second_string;
        }
    } else {
        return minute_string;
    }
}

function seconds_to_seconds(seconds, function_setting) {
    var second_string = '';

    if(seconds == 1) {
        second_string += seconds + ' ' + function_setting.wrapperr_second;
    } else {
        second_string += seconds + ' ' + function_setting.wrapperr_second_plural;
    }

    return second_string;
}

function number_with_spaces(number) {

    if(isNaN(number)) {
        return number;
    }

    return number.toString().replace(/\B(?=(\d{3})+(?!\d))/g, " ");
}

function play_plays(plays) {
    plays = parseInt(plays);

    if(plays == 1) {
        var play_string = number_with_spaces(plays) + ' ' + functions.wrapperr_play;
    } else {
        var play_string = number_with_spaces(plays) + ' ' + functions.wrapperr_play_plural;
    }

    return play_string;
}

function pad_number(num, size) {
    num = num.toString();
    while (num.length < size) num = "0" + num;
    return num;
}

// Escape a value for HTML text or a quoted attribute. Statistics, titles,
// user names and config text come from Tautulli, Plex or a shared link, so
// every such value is escaped before it is concatenated into markup.
function escapeHtml(value) {
    return String(value)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

// --- Shared markup (STYLE_GUIDE.md §5) ---------------------------------------

// assetUrl gives the URL of a file in web/assets/. Admin pages set `root` to
// the URL base; the front page uses a relative path, which already works
// under a sub-path.
// --- Page text -----------------------------------------------------------------

// Wording of the public pages (front page, wrapped page, share links). Admins
// change it under wrapperr_customize; the server sends it as wrapperr_text in
// the version reply (STYLE_GUIDE.md §6). These defaults cover the moment
// before that reply arrives and must match files/configDefault.json
// (checked by TestPageTextDefaultsMatchJS).
var pageTextDefaults = {
    "wrapperr_plex_sign_in": "Sign in using Plex",
    "wrapperr_loading": "Loading...",
    "wrapperr_unwrap": "Unwrap",
    "wrapperr_sign_out": "Sign out",
    "wrapperr_search_empty": "Enter your Plex username or email.",
    "wrapperr_not_configured": "Wrapperr is not set up yet. Ask the server admin to finish the setup.",
    "wrapperr_popup_blocked": "The Plex sign-in window did not open. Allow pop-ups for this site and try again.",
    "wrapperr_plex_error": "Plex sign-in could not start. Try again in a moment.",
    "wrapperr_api_error": "The server's reply could not be read. Try again in a moment.",
    "wrapperr_share_button": "Share wrapped page",
    "wrapperr_return": "Return",
    "wrapperr_share_link_title": "Shareable link (valid for 7 days):",
    "wrapperr_share_link_copy": "Copy the link",
    "wrapperr_share_link_open": "Open the link",
    "wrapperr_share_link_delete": "Delete the link",
    "wrapperr_share_link_delete_confirm": "Delete this link? It stops working for everyone you shared it with.",
    "wrapperr_share_link_copied": "Link copied.",
    "wrapperr_share_link_copy_failed": "Could not copy the link. It is selected: copy it by hand."
};
var pageTextValues = {};

// pageText returns the admin's wording for key, or the default.
function pageText(key) {
    var value = pageTextValues[key];
    return (typeof value === "string" && value !== "") ? value : pageTextDefaults[key];
}

// setPageText stores the wording from the version reply and applies it to
// static markup: data-page-text="key" sets the text, data-page-text-alt the
// alt text.
function setPageText(text) {
    pageTextValues = text || {};
    document.querySelectorAll("[data-page-text]").forEach(function(element) {
        element.textContent = pageText(element.getAttribute("data-page-text"));
    });
    document.querySelectorAll("[data-page-text-alt]").forEach(function(element) {
        element.alt = pageText(element.getAttribute("data-page-text-alt"));
    });
}

function assetUrl(file) {
    return (typeof root === "string" ? root : ".") + "/assets/" + file;
}

// dataAttributes turns {userId: 3} into ' data-user-id="3"'.
function dataAttributes(data) {
    var attrs = "";
    for (var name in data || {}) {
        if (Object.prototype.hasOwnProperty.call(data, name)) {
            var attr = name.replace(/[A-Z]/g, function(c) { return "-" + c.toLowerCase(); });
            attrs += ' data-' + attr + '="' + escapeHtml(data[name]) + '"';
        }
    }
    return attrs;
}

// buttonHtml builds the standard button (§5.2): yellow, icon left of the label.
// opts: label, icon (file in assets/), id, action, type, className, title,
// data ({name: value} for data-* attributes), disabled, controls (id of a
// collapsible element it opens: adds aria-controls and aria-expanded). The label element gets
// the id "<id>_text" so a page can change the text later. type is left out
// unless given, so a button keeps the browser default inside a form.
function buttonHtml(opts) {
    var attrs = ' class="form-control btn' + (opts.className ? ' ' + escapeHtml(opts.className) : '') + '"';
    if (opts.type) { attrs += ' type="' + escapeHtml(opts.type) + '"'; }
    if (opts.id) { attrs += ' id="' + escapeHtml(opts.id) + '" name="' + escapeHtml(opts.id) + '"'; }
    if (opts.action) { attrs += ' data-action="' + escapeHtml(opts.action) + '"'; }
    if (opts.title) { attrs += ' title="' + escapeHtml(opts.title) + '"'; }
    attrs += dataAttributes(opts.data);
    if (opts.disabled) { attrs += ' disabled'; }
    if (opts.controls) { attrs += ' aria-controls="' + escapeHtml(opts.controls) + '" aria-expanded="false"'; }

    var labelId = opts.id ? ' id="' + escapeHtml(opts.id) + '_text"' : '';
    return '<button' + attrs + '>' +
        '<img src="' + escapeHtml(assetUrl(opts.icon)) + '" class="btn_logo" alt="">' +
        '<span class="btn-label"' + labelId + '>' + escapeHtml(opts.label) + '</span>' +
        '</button>';
}

// iconButtonHtml builds an icon-only button (§5.2): for table rows and the
// share-link box. title is required: it is the button's only label.
// opts: icon, title, action, id, className, data.
function iconButtonHtml(opts) {
    var attrs = ' type="button" class="icon-btn' + (opts.className ? ' ' + escapeHtml(opts.className) : '') + '"';
    if (opts.id) { attrs += ' id="' + escapeHtml(opts.id) + '"'; }
    if (opts.action) { attrs += ' data-action="' + escapeHtml(opts.action) + '"'; }
    attrs += ' title="' + escapeHtml(opts.title) + '" aria-label="' + escapeHtml(opts.title) + '"';
    attrs += dataAttributes(opts.data);
    return '<button' + attrs + '><img src="' + escapeHtml(assetUrl(opts.icon)) + '" alt=""></button>';
}

// showFormMessage shows a result next to a form (§7) in an element with the
// form-message class. state: "error", "success", or "" for plain text. An
// empty text hides the element.
function showFormMessage(elementId, text, state) {
    var element = document.getElementById(elementId);
    if (!element) {
        return;
    }
    element.textContent = text || "";
    element.className = "form-message" + (text && state ? " form-message-" + state : "");
}

// setButtonEnabled enables or disables a button; CSS dims disabled buttons.
function setButtonEnabled(elementId, enabled) {
    var element = document.getElementById(elementId);
    if (element) {
        element.disabled = !enabled;
    }
}

// shareLinkHtml builds the share-link box (§5.13): heading, the URL in a white
// bar, and copy / open / delete buttons. Elements are named after prefix:
// <prefix>_title, <prefix>_box, <prefix>_url and <prefix>_message. Both start
// hidden; showShareLink fills in the URL and shows them. deleteAction is the
// page's action for deleting the link, or "" when it cannot be deleted.
function shareLinkHtml(prefix, deleteAction) {
    var html = '';
    html += '<div class="form-group share-link-title" id="' + prefix + '_title" hidden>';
    html += '<p class="share-link-heading">' + escapeHtml(pageText("wrapperr_share_link_title")) + '</p>';
    html += '</div>';
    html += '<div class="form-group share-link" id="' + prefix + '_box" hidden>';
    html += '<div class="share-link-bar">';
    html += '<span class="share_wrapped_url" id="' + prefix + '_url"></span>';
    html += iconButtonHtml({icon: "share.svg", title: pageText("wrapperr_share_link_copy"), action: "copy_share_link", data: {target: prefix}});
    html += iconButtonHtml({icon: "external-link.svg", title: pageText("wrapperr_share_link_open"), action: "open_share_link", data: {target: prefix}});
    if (deleteAction) {
        html += iconButtonHtml({icon: "trash.svg", title: pageText("wrapperr_share_link_delete"), action: deleteAction, data: {target: prefix}});
    }
    html += '</div>';
    html += '<div class="form-message" id="' + prefix + '_message"></div>';
    html += '</div>';
    return html;
}

// showShareLink shows the box made by shareLinkHtml with the given URL, or
// hides it when url is empty.
function showShareLink(prefix, url) {
    document.getElementById(prefix + '_url').textContent = url || "";
    document.getElementById(prefix + '_title').hidden = !url;
    document.getElementById(prefix + '_box').hidden = !url;
    showFormMessage(prefix + '_message', "");
}

// --- Event handling ------------------------------------------------------------

// Event handling without inline handlers, which the Content-Security-Policy
// blocks. Markup names an action in a data attribute, and each page script
// registers the functions those names may call:
//
//   registerActions({ sign_out: function() { sign_out(); } });
//   <button data-action="sign_out">        click: calls the action
//   <form data-submit="log_in">            submit: calls the action
//
// Actions get the element and the event; arguments travel in other data-*
// attributes. Only registered names can be called. Every form submit is
// cancelled: forms here are handled in JavaScript and never post themselves.
var registeredActions = {};

function registerActions(actions) {
    for (var name in actions) {
        if (Object.prototype.hasOwnProperty.call(actions, name)) {
            registeredActions[name] = actions[name];
        }
    }
}

function runAction(name, element, event) {
    if (!name) {
        return;
    }
    if (!Object.prototype.hasOwnProperty.call(registeredActions, name)) {
        console.error("Unknown action: " + name);
        return;
    }
    registeredActions[name](element, event);
}

document.addEventListener("click", function(event) {
    var element = event.target.closest("[data-action]");
    if (element && !element.disabled) {
        runAction(element.getAttribute("data-action"), element, event);
    }
});

document.addEventListener("submit", function(event) {
    event.preventDefault();
    var form = event.target;
    runAction(form.getAttribute("data-submit"), form, event);
});

// Shared actions used by several pages.
registerActions({
    go_to: function(element) { window.location.href = element.getAttribute("data-href"); },
    reload_page: function() { location.reload(); },
    copy_share_link: function(element) {
        var prefix = element.getAttribute("data-target");
        var urlElement = document.getElementById(prefix + "_url");
        var copied = function() { showFormMessage(prefix + "_message", pageText("wrapperr_share_link_copied"), "success"); };
        // navigator.clipboard only exists on HTTPS pages and localhost. On a
        // plain-HTTP server, select the link and fall back to execCommand;
        // the selection also lets the user copy it by hand.
        var fallback = function() {
            var range = document.createRange();
            range.selectNodeContents(urlElement);
            var selection = window.getSelection();
            selection.removeAllRanges();
            selection.addRange(range);
            var ok = false;
            try { ok = document.execCommand("copy"); } catch (e) { ok = false; }
            if (ok) {
                copied();
            } else {
                showFormMessage(prefix + "_message", pageText("wrapperr_share_link_copy_failed"), "error");
            }
        };
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(urlElement.textContent).then(copied, fallback);
        } else {
            fallback();
        }
    },
    open_share_link: function(element) {
        var url = document.getElementById(element.getAttribute("data-target") + "_url").textContent;
        window.open(url, "_blank", "noopener");
    },
    toggle_hidden_form: function(element) { toggle_hidden_form(element.getAttribute("data-target"), element); }
});
