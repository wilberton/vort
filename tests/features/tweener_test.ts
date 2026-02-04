
const Easing = 
{
	Linear: 0,
	EaseIn: 1,
	EaseOut: 2,
	EaseInOut: 3,
	EaseInBack: 4,
	EaseOutBack: 5,
	EaseKick: 6,
	EaseOutBounce: 7,
	EaseOutElastic: 8,
}

class CTweener
{
	constructor() {
		this.tweens = [];
	}

	AddTween(startVal, endVal, duration, setFunc) 
	{
		var tween = {
			start : startVal,
			end : endVal,
			duration : duration,
			t : 0.0,
			delay : 0.0,
			ease : Easing.Linear,
			setValue : setFunc,
			useScaledTime : false,
			Delay : function(delay) {
				this.delay = delay;
				return this;
			},
			OnCompleted : function(func) {
				this.onCompleted = func;
				return this;
			},
			Ease : function(ease) {
				this.ease = ease;
				return this;
			},
			UseScaledTime() {
				this.useScaledTime = true;
				return this;
			}
		};
		this.tweens.push(tween);
		return tween;
	}

	AddGameTween(startVal, endVal, duration, setFunc) 
	{
		return this.AddTween(startVal, endVal, duration, setFunc).UseScaledTime();
	}

	RemoveAllGameTweens()
	{
		let tweens = this.tweens;
		for(let i = tweens.length - 1; i >= 0; i--)
		{
			if(tweens[i].useScaledTime)
				tweens.splice(i, 1);
		}
	}

	RemoveTween(tween)
	{
		let tweens = this.tweens;
		for(let i=0; i<tweens.length; ++i)
		{
			if(tweens[i] == tween)
			{
				tweens[i] = tweens[tweens.length-1];
				tweens.pop();
				return;
			}
		}
	}

	ForceComplete(tween)
	{
		if(tween && !tween.completed)
		{
			tween.t = 1.0;
			tween.delay = 0.0;
			tween.completed = true;

			var t = this.CalcEase(tween.t, tween.ease);
			var val = (1.0-t) * tween.start + t * tween.end;
			if(tween.setValue)
				tween.setValue(val);

			if(tween.onCompleted)
				tween.onCompleted();

			this.RemoveTween(tween);
		}
	}

	DelayCall(func, delay, isGameplay) 
	{
		var tween = this.AddTween(0,0,1,null);

		// gameplay tweens will be paused when the game is paused, and auto-deleted if the level is restarted/exited
		if(isGameplay)
			tween.UseScaledTime();

		tween.t = 1.0; // mark as completed immediately
		tween.delay = delay;
		tween.onCompleted = func;
	}

	Update(dT, scaledDT)
	{
		var completedSomeTweens = false;
		for(var i=0; i<this.tweens.length; ++i) {
			let tween = this.tweens[i];
			let time = tween.useScaledTime ? scaledDT : dT;

			if(tween.delay > 0.0) {
				tween.delay -= time;
				continue;
			}

			tween.t += time / tween.duration;
			if(tween.t >= 1.0) {
				tween.t = 1.0;
				tween.completed = true;
				completedSomeTweens = true;
			}
			var t = this.CalcEase(tween.t, tween.ease);
			var val = (1.0-t) * tween.start + t * tween.end;
			if(tween.setValue)
				tween.setValue(val);

			if(tween.completed && tween.onCompleted)
				tween.onCompleted();
		}

		if(completedSomeTweens) {
			this.tweens = this.tweens.filter(function(val, idx, array) {
				return !val.completed;
			});
		}
	}

	CalcEase(t, ease) 
	{
		const velocity = 3.0; // gives a default overshoot for ease in/out back.
		switch(ease)
		{
			case Easing.Linear:
				return t;
			case Easing.EaseIn:
				return t*t*t;
			case Easing.EaseOut:
				t = 1.0 - t;
				return 1.0 - t*t*t;
			case Easing.EaseInOut:
				return 3.0*t*t - 2.0*t*t*t;
			case Easing.EaseInBack:
				return t*t*((velocity+1.0)*t - velocity);
			case Easing.EaseOutBack:
				t = t - 1.0;
				return t*t*((velocity+1.0)*t + velocity) + 1.0;
			case Easing.EaseOutBounce:
				{
					const damp = Math.exp(-5.0 * t);
					const p = 0.3075;
					const sin = Math.sin(2.0 * Math.PI * (t-0.25*p) / p);
					return 1.0 - Math.abs(sin) * damp;
				}
			case Easing.EaseOutElastic:
				{
					const damp = Math.exp(-5.0 * t);
					const p = 0.3075;
					const sin = Math.sin(2.0 * Math.PI * (t-0.25*p) / p);
					return 1.0 + sin * damp;
				}
			case Easing.EaseKick:
				if(t < 0.3)
				{
					t = 1.0 - t / 0.3;
					return 1.0 - t*t*t;
				}
				else
				{
					t = (t-0.3) / 0.7;
					return 1.0 - (3.0*t*t - 2.0*t*t*t);
				}
		}
	}
};

let Tweener = new CTweener();

const tween = Tweener.AddTween(0, 100, 1, (val) => {
	console.log(val);
}).Delay(1).Ease(Easing.EaseIn);

if (tween.start != 0) { throw "tween fail"; }
if (tween.end != 100) { throw "tween fail"; }
if (tween.duration != 1) { throw "tween fail"; }
if (tween.ease != Easing.EaseIn) { throw "tween fail"; }
if (tween.delay != 1) { throw "tween fail"; }
 

