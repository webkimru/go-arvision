$(document).ready(function() {

	function vibrate(val){
	  if("vibrate" in navigator)  return navigator.vibrate(val);
	  if("oVibrate" in navigator)  return navigator.oVibrate(val);
	  if("mozVibrate" in navigator)  return navigator.mozVibrate(val);
	  if("webkitVibrate" in navigator)  return navigator.webkitVibrate(val);
	}

	//Цели для Яндекс.Метрики и Google Analytics
	$(".count_element").on("click", (function() {
		ga("send", "event", "goal", "goal");
		yaCounterXXXXXXXX.reachGoal("goal");
		return true;
	}));

	//SVG Fallback
	if(!Modernizr.svg) {
		$("img[src*='svg']").attr("src", function() {
			return $(this).attr("src").replace(".svg", ".png");
		});
	};

	$(window).scroll(function (event) {
		myY = $(this).scrollTop();
		if (myY > 74) {
			$('.up').addClass('show');
			$('.wrap').height(80);

		} else {
			$('.up').removeClass('show');
		}
	});
	if (typeof(myY) == 'undefined') myY=0;

	//Кнопка "Наверх"
	//Документация:
	//http://api.jquery.com/scrolltop/
	//http://api.jquery.com/animate/
	$(".up").click(function () {
		var u = window.pageYOffset;
		vibrate(50);
		$("body, html").animate({
			scrollTop: 0
		}, 800+u/5, 'easeOutQuart');
		return false;
	});

	//Мозайка
	$('.works').masonry({
	  // options
	  itemSelector: '.work',
	  percentPosition: true,
	  columnWidth: 265
	});

	$('a[href*=#]').bind("click", function(e){
		var anchor = $(this);
		var d = $(anchor.attr('href')).offset().top-7;
		$('html, body').stop().animate({
		scrollTop: d
		}, 1000+d/5, 'easeInOutQuint');
		e.preventDefault();
		return false;
	});
//	$(".scroll").click(function() {
	//	$.scrollTo($(".div"), 800, {offset: -90});
//		$.scrollTo(this.getAttribute('id'), 800, {offset: -7});
//	});
	$('a').click(function () {
		vibrate(50);
	});

	$(".popup").fancybox({

		fitToView: false,
		//autoSize: false,

		afterLoad: function () {
			$(".container-fluid").addClass("blur");
			this.height = $(this.element).data("height");
			$("body").css({"overflow-y":"visible"});
		},
		afterClose: function () {
			$("body *:not(.fancybox-overlay, .fancybox-overlay *)").removeClass("blur");
		},
		tpl: {
			closeBtn: '<div style=""><a title="Close" class="fancybox-item my-fancybox-close" href="javascript:;"><span style="background-color:rgba(1, 1, 1, 0.5);padding:7px 9px 4px 9px;position:fixed;top:24px;color:#fff;display:block"><i class="in-close2"></i></span></a></div>'
		},
		openEffect	: "elastic",
		closeEffect	: "elastic",
		'type': 'iframe',
		'padding': 0,
		'margin': [60, 0, 0, 0],
		'scrolling': 'auto',
		'iframe': {'scrolling': 'no'},
		'minWidth': '265',
		'maxWidth': '900',
		'width': '100%'
	});

	$(".wpopup").fancybox({

		fitToView: false,
		//autoSize: false,

		afterLoad: function () {
			$(".container-fluid").addClass("blur");
			this.height = $(this.element).data("height");
			$("body").css({"overflow-y":"visible"});
		},
		afterClose: function () {
			$("body *:not(.fancybox-overlay, .fancybox-overlay *)").removeClass("blur");
		},
		tpl: {
			closeBtn: '<div style=""><a title="Close" class="fancybox-item my-fancybox-close" href="javascript:;"><span style="background-color:rgba(1, 1, 1, 0.5);padding:7px 9px 4px 9px;position:fixed;top:24px;color:#fff;display:block"><i class="in-close2"></i></span></a></div>'
		},
		openEffect	: "elastic",
		closeEffect	: "elastic",
		'type': 'iframe',
		'padding': 0,
		'margin': [60, 0, 0, 0],
		'scrolling': 'auto',
		'iframe': {'scrolling': 'no'},
		'minWidth': '265',
		'maxWidth': '1400',
		'width': '100%'

	});

	//Аякс отправка форм
	//Документация: http://api.jquery.com/jquery.ajax/
	$("#sorder").submit(function() {
		$.ajax({
			type: "POST",
			url: "/order",
			data: $(this).serialize(),
			success: function(data) {
				$.opopup({
					'content':data
				});
				if (statSend) {
					$("#sorder").trigger("reset");
				}
			}
		});
		return false;
	});

	//Chrome Smooth Scroll
	/*try {
		$.browserSelector();
		if($("html").hasClass("chrome")) {
			$.smoothScroll();
		}
	} catch(err) {

	};*/

	$("img, a").on("dragstart", function(event) { event.preventDefault(); });

});
