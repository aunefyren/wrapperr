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
    toggle_hidden_form: function(element) { toggle_hidden_form(element.getAttribute("data-target")); }
});
