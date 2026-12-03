$(function(){

	var owl = $("#owl");
	owl.owlCarousel({
		items : 1,
		autoHeight : false,
		itemsDesktop : [1199,1],
		itemsDesktopSmall : [980,1],
		itemsTablet: [768,1],
		pagination : true,
		dots: true
		//autoPlay: 8000
	});
	$(".owl__button_next").click(function() {
		owl.trigger("owl.next");
	});
	$(".owl__button_prev").click(function() {
		owl.trigger("owl.prev");
	});


});