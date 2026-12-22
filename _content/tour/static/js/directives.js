/* Copyright 2012 The Go Authors.   All rights reserved.
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file.
 */
'use strict';

/* Directives */

angular.module('tour.directives', []).

// course-ad is attached to the route-owned editor view. A failed AdSense
// request is contained by the helper, so it cannot interrupt navigation.
directive('courseAd', ['$window', 'tourPolicy', function(win, tourPolicy) {
    function report(error) {
        if (win.console && typeof win.console.warn === 'function') {
            win.console.warn('course ad lifecycle failed', error);
        }
    }

    return {
        restrict: 'A',
        link: function(scope, elm) {
			if (!tourPolicy.tourAdsEnabled) return;
            var lifecycle = win.goDevCourseAd;
            if (!lifecycle || typeof lifecycle.mount !== 'function') {
                if (win.console && typeof win.console.warn === 'function') {
                    win.console.warn('course ad lifecycle is unavailable');
                }
                return;
            }
            try {
                lifecycle.mount(elm[0]);
            } catch (error) {
                report(error);
            }
            scope.$on('$destroy', function() {
                try {
                    lifecycle.unmount(elm[0]);
                } catch (error) {
                    report(error);
                }
            });
        }
    };
}]).

// onpageup executes the given expression when Page Up is released.
directive('onpageup', function() {
    return function(scope, elm, attrs) {
        elm.attr('tabindex', 0);
        elm.keyup(function(evt) {
            var key = evt.which || evt.keyCode;
            if (key == 33 && !evt.ctrlKey) {
                scope.$apply(attrs.onpageup);
                evt.preventDefault();
            }
        });
    };
}).

// onpagedown executes the given expression when Page Down is released.
directive('onpagedown', function() {
    return function(scope, elm, attrs) {
        elm.attr('tabindex', 0);
        elm.keyup(function(evt) {
            var key = evt.which || evt.keyCode;
            if (key == 34 && !evt.ctrlKey) {
                scope.$apply(attrs.onpagedown);
                evt.preventDefault();
            }
        });
    };
}).

// autofocus sets the focus on the given element when the condition is true.
directive('autofocus', function() {
    return function(scope, elm, attrs) {
        elm.attr('tabindex', 0);
        scope.$watch(function() {
            return scope.$eval(attrs.autofocus);
        }, function(val) {
            if (val === true) $(elm).focus();
        });
    };
}).

// imports-checkbox activates and deactivates
directive('importsCheckbox', ['editor',
    function(editor) {
        return function(scope, elm) {
            elm.click(function() {
                editor.toggleImports();
                scope.$digest();
            });
            scope.editor = editor;
        };
    }
]).

// syntax-checkbox activates and deactivates
directive('syntaxCheckbox', ['editor',
    function(editor) {
        return function(scope, elm) {
            elm.click(function() {
                editor.toggleSyntax();
                scope.$digest();
            });
            scope.editor = editor;
        };
    }
]).

// vertical-slide creates a sliding separator between the left and right elements.
// e.g.:
// <div id="header">Some content</div>
// <div vertical-slide top="#header" bottom="#footer"></div>
// <div id="footer">Some footer</div>
directive('verticalSlide', ['editor',
    function(editor) {
        return function(scope, elm, attrs) {
            // The lesson is the inline-start pane and the editor is the
            // inline-end pane. Store and apply the lesson's logical width so
            // the same splitter contract works in both LTR and RTL layouts.
            var moveTo = function(size) {
                var max = elm.parent()[0].getBoundingClientRect().width;
                if (size < 0) {
                    size = 0;
                }
                if (size > max) {
                    size = max;
                }
                elm.css({
                    'inset-inline-start': size,
                    'inset-inline-end': 'auto'
                });
                $(attrs.left).width(size);
                $(attrs.right).css({
                    'inset-inline-start': size,
                    'inset-inline-end': 0
                });
                editor.x = size;
            };

            elm.draggable({
                axis: 'x',
                drag: function(event) {
                    var bounds = elm.parent()[0].getBoundingClientRect();
                    var size = document.documentElement.dir === 'rtl'
                        ? bounds.right - event.clientX
                        : event.clientX - bounds.left;
                    moveTo(size);
                    return true;
                },
                containment: 'parent',
            });

            if (editor.x !== undefined) {
                moveTo(editor.x);
            }
        };
    }
]).

// horizontal-slide creates a sliding separator between the top and bottom elements.
// <div id="menu">Some menu</div>
// <div vertical-slide left="#menu" bottom="#content"></div>
// <div id="content">Some content</div>
directive('horizontal-slide', ['editor',
    function(editor) {
        return function(scope, elm, attrs) {
            var moveTo = function(y) {
                var top = $(attrs.top).offset().top;
                if (y < top) {
                    y = top;
                }
                elm.css('top', y - top);
                $(attrs.top).height(y - top);
                $(attrs.bottom).offset({
                    top: y,
                    height: 0
                });
                editor.y = y;
            };
            elm.draggable({
                axis: 'y',
                drag: function(event) {
                    moveTo(event.clientY);
                    return true;
                },
                containment: 'parent',
            });

            if (editor.y !== undefined) {
                moveTo(editor.y);
            }
        };
    }
]).

directive('tableOfContentsButton', ['i18n', function(i18n) {
    return {
        restrict: 'A',
        templateUrl: '/tour/static/partials/toc-button.html',
        link: function(scope) {
            scope.tocMessage = i18n.l('toc.title');
        }
    };
}]).

// side bar with dynamic table of contents
directive('tableOfContents', ['$routeParams', 'toc',
    function($routeParams, toc) {
        return {
            restrict: 'A',
            templateUrl: '/tour/static/partials/toc.html',
            link: function(scope, elm) {
                scope.toc = toc;
                scope.params = $routeParams;
                scope.tocOpen = false;
                var expandedLessons = {};

                scope.isLessonExpanded = function(id) {
                    return expandedLessons[id] === undefined
                        ? id === scope.params.lessonId : expandedLessons[id];
                };

                scope.toggleLesson = function(id) {
                    expandedLessons[id] = !scope.isLessonExpanded(id);
                };

                scope.$watch(function() {
                    return scope.params.lessonId;
                }, function() {
                    expandedLessons = {};
                });

                scope.toggleTOC = function() {
                    if (!scope.tocOpen) expandedLessons = {};
                    scope.tocOpen = !scope.tocOpen;
                };

                scope.hideTOC = function(fullScreenOnly) {
                    if (fullScreenOnly && !window.matchMedia('(max-width: 600px)').matches) {
                        return;
                    }
                    scope.tocOpen = false;
                };

                function escapeTOC(event) {
                    var trigger = document.querySelector('[table-of-contents-button] button');
                    if (event.key === 'Escape' && scope.tocOpen &&
                        (elm[0].contains(event.target) || event.target === trigger)) {
                        event.preventDefault();
                        scope.$apply(function() { scope.hideTOC(false); });
                        trigger.focus();
                    }
                }
                $(document).on('keydown', escapeTOC);
                scope.$on('$destroy', function() {
                    $(document).off('keydown', escapeTOC);
                });
            }
        };
    }
]).

directive('feedbackButton', ['i18n', 'feedbackConfig', function(i18n, feedbackConfig) {
    return {
        restrict: 'A',
        templateUrl: '/tour/static/partials/feedback-button.html',
        link: function(scope, elm, attrs) {
            scope.feedbackMessage = i18n.l('feedback.open');

            elm.on('click', function() {
                var customURL = feedbackConfig.customURL;
                if (customURL) {
                    window.open(customURL);
                    return;
                }

                var context = window.location.pathname === '/tour/list'
                    ? '/tour/list'
                    : '/tour/' + scope.params.lessonId + '/' + scope.params.pageNumber;
                context = window.location.protocol + '//' + window.location.host + context;
                var title = i18n.l('feedback.issue_title');
                var body = i18n.l('feedback.context') + ': '+ context + '\n\n'+ i18n.l('feedback.issue_body');
                var url = 'https://' + feedbackConfig.githubRepo + '/issues/new'
                    + '?title=' + encodeURIComponent(title)
                    + '&body=' + encodeURIComponent(body);
                window.open(url);
            });
        }
    };
}]);
