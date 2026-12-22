/* Copyright 2012 The Go Authors.   All rights reserved.
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file.
 */
'use strict';

/* Controllers */


angular.module('tour.controllers', []).

controller('ListCtrl', ['$scope', 'i18n', 'seo',
    function($scope, i18n, seo) {
        $scope.listHeading = i18n.l('tour.list_heading');
        seo.list();
    }
]).

// Navigation controller
controller('EditorCtrl', ['$scope', '$routeParams', '$location', 'toc', 'lessons', 'i18n', 'run', 'fmt', 'editor', 'analytics', 'storage', 'seo', 'tourPolicy',
    function($scope, $routeParams, $location, toc, lessons, i18n, run, fmt, editor, analytics, storage, seo, tourPolicy) {

        $scope.toc = toc;
		$scope.tourPolicy = tourPolicy;
        $scope.lessonId = $routeParams.lessonId;
        $scope.curPage = parseInt($routeParams.pageNumber);
        $scope.curFile = 0;
        $scope.job = null;
        $scope.editorUI = {
            syntax: i18n.l('editor.syntax'),
            imports: i18n.l('editor.imports'),
            on: i18n.l('editor.on'),
            off: i18n.l('editor.off'),
            run: i18n.l('editor.run'),
            kill: i18n.l('editor.kill'),
            format: i18n.l('editor.format'),
            reset: i18n.l('editor.reset')
        };

        $scope.nextPageClick = function(event) {
            event.preventDefault();
            $scope.nextPage();
        };
        $scope.prevPageClick = function(event) {
            event.preventDefault();
            $scope.prevPage();
        };
        $scope.nextPage = function() {
            $scope.gotoPage($scope.curPage + 1);
        };
        $scope.prevPage = function() {
            $scope.gotoPage($scope.curPage - 1);
        };
        function pageDestination(page) {
            var lessonId = $scope.lessonId;
            if (page >= 1 && page <= lessons[lessonId].Pages.length) {
                return {lessonId: lessonId, page: page};
            }
            lessonId = (page < 1) ? toc.prevLesson(lessonId) : toc.nextLesson(lessonId);
            if (lessonId === '') {
                return null;
            }
            return {lessonId: lessonId, page: (page < 1) ? lessons[lessonId].Pages.length : 1};
        }
        $scope.navigationLabel = function(direction) {
            if (!pageDestination($scope.curPage + direction)) {
                return i18n.l('toc.title');
            }
            return i18n.l(direction < 0 ? 'navigation.previous_page' : 'navigation.next_page');
        };
        $scope.gotoPage = function(page) {
            $scope.kill();
            var destination = pageDestination(page);
            if (!destination) {
                $location.path('/tour/list');
                return;
            }
            var l = destination.lessonId;
            page = destination.page;
            if (l === $scope.lessonId) {
                $scope.curPage = page;
            }
            $location.path('/tour/' + l + '/' + page);
            seo.page(l, page, lessons[l], lessons[l].Pages[page - 1]);
            $scope.openFile($scope.curFile);
            analytics.trackView();
        };
        $scope.openFile = function(file) {
            $scope.curFile = file;
            editor.paint();
        };

        function log(mode, text) {
            $('.output.active').html('<pre class="' + mode + '">' + text + '</pre>');
        }

        function clearOutput() {
            $('.output.active').html('');
        }

        function file() {
            return lessons[$scope.lessonId].Pages[$scope.curPage - 1].Files[$scope.curFile];
        }

        // When a keyboard-activated Run/Kill control disappears, move focus
        // to its replacement after Angular updates the visible controls.
        function moveToolFocus(fromID, toID) {
            var from = document.getElementById(fromID);
            var to = document.getElementById(toID);
            if (!from || !to || document.activeElement !== from) return;
            window.setTimeout(function() {
                if (to.offsetWidth && (document.activeElement === from ||
                    document.activeElement === document.body)) to.focus();
            }, 0);
        }

        $scope.run = function() {
            log('info', i18n.l('execution.waiting'));
            var f = file();
            $scope.job = run(f.Content, $('.output.active > pre')[0], {
                path: f.Name
            }, function() {
                moveToolFocus('kill', 'run');
                $scope.job = null;
                if (!$scope.$root.$$phase) $scope.$apply();
            });
            moveToolFocus('run', 'kill');
        };

        $scope.kill = function() {
            if ($scope.job !== null) $scope.job.Kill();
        };

        $scope.format = function() {
            log('info', i18n.l('execution.waiting'));
            fmt(file().Content, editor.imports).then(
                function(data) {
                    if (data.data.Error !== '') {
                        log('stderr', data.data.Error);
                        return;
                    }
                    clearOutput();
                    file().Content = data.data.Body;
                },
                function() {
                    log('stderr', i18n.l('execution.communication_error'));
                });
        };

        $scope.reset = function() {
            file().Content = file().OrigContent;
        };

        $scope.gotoPage($scope.curPage);

        // Store changes on the current file to local storage.
        $scope.$watch(function() {
            var f = file();
            return f && f.Content;
        }, function(val) {
            if (val) storage.set(file().Hash, val);
        });
    }
]);
