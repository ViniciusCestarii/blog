// Cat nose easter egg: a storm of flying posts, then a random one is picked.
var nose = document.querySelector(".cat-nose");

function rand(a, b) {
  return a + Math.random() * (b - a);
}

function paper(post) {
  var el = document.createElement("div");
  el.className = "paper";
  var parent = el;
  for (var i = 0; i < 8; i++) {
    var s = document.createElement("div");
    s.className = "strip";
    s.style.setProperty("--i", i);
    if (post.cover) s.style.backgroundImage = "url('" + post.cover + "')";
    parent.appendChild(s);
    parent = s;
  }
  var t = document.createElement("p");
  t.textContent = post.title;
  el.appendChild(t);
  return el;
}

function fly(stage, post, n) {
  var el = paper(post);
  stage.appendChild(el);
  var W = innerWidth, H = innerHeight;
  var x0 = rand(-0.1, 1.1) * W, x1 = x0 + rand(-0.5, 0.5) * W, xm = (x0 + x1) / 2 + rand(-0.3, 0.3) * W;
  var r = rand(-60, 60), s = rand(0.6, 1.1);
  function at(x, y, z, rz, rx, ry) {
    return "translate(" + x + "px," + y + "px) translate(-50%,-50%) translateZ(" + z + "px) rotate(" + rz + "deg) rotateX(" + rx + "deg) rotateY(" + ry + "deg) scale(" + s + ")";
  }
  el.animate([
    { transform: at(x0, H + 300, rand(-400, 0), r, rand(-60, 60), rand(-60, 60)) },
    { transform: at(xm, H / 2, rand(-300, 200), r + rand(-120, 120), rand(-60, 60), rand(-80, 80)) },
    { transform: at(x1, -300, rand(-400, 0), r + rand(-240, 240), rand(-60, 60), rand(-60, 60)) }
  ], { duration: rand(1700, 2600), delay: n * 70, easing: "cubic-bezier(.3,.1,.6,1)", fill: "both" });
}

nose.addEventListener("click", function (e) {
  e.preventDefault();
  if (document.querySelector(".paper-storm")) return;
  var posts = JSON.parse(nose.dataset.posts);
  var pick = posts[Math.floor(Math.random() * posts.length)];
  var url = "/posts/" + pick.slug;
  var stage = document.createElement("div");
  stage.className = "paper-storm";
  document.body.appendChild(stage);
  for (var n = 0; n < 18; n++) fly(stage, posts[n % posts.length], n);

  setTimeout(function () {
    var el = paper(pick);
    el.classList.add("picked");
    stage.appendChild(el);
    el.animate([
      { transform: "translate(-50%,-50%) translateZ(-2000px) rotate(-280deg) rotateX(70deg)", opacity: 0 },
      { opacity: 1, offset: 0.2 },
      { transform: "translate(-50%,-50%)", opacity: 1 }
    ], { duration: 1400, easing: "cubic-bezier(.2,.8,.3,1)", fill: "both" })
      .finished.then(function () {
        setTimeout(function () { location = url; }, 900);
      });
  }, 1900);
});

// Coming back with the back button restores the page as it was left.
addEventListener("pageshow", function () {
  var stage = document.querySelector(".paper-storm");
  if (stage) stage.remove();
});
