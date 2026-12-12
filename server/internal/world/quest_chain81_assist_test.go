package world

import (
	"strings"
	"testing"

	"sa/server/internal/proto"
)

// 金飞：救回布兰恩并拿到研究报告（19699）后，霍特雷敦助手应放行进伊尼机场（5579），不能再只说「走开」。
func TestQuestChain81EdenAssistant(t *testing.T) {
	w, db, g := setup(t)
	if g.Floors[5579] == nil {
		t.Skip("没有 5579")
	}
	assist := findNPC(t, w, "WarpMan", "add80/eden1/init/eden81_9w")
	c, cl := besideNPC(t, w, db, "edenfly", assist)
	id := int(c.ID)

	// 还没报告：应说走开
	w.Talk(id, assist.id)
	msgs := cl.take()
	if win, ok := find[*proto.NpcWindow](msgs); ok {
		t.Fatalf("没报告时不应出现放行窗口：%+v", win)
	}
	if say, ok := find[*proto.NpcTalk](msgs); !ok || !strings.Contains(say.Text, "走开") {
		t.Fatalf("没报告时应说走开：%+v", msgs)
	}

	// 进行中且有研究报告：应放行并传到 5579
	w.Do(func() { w.players[id].setEventNow(81) })
	giveItem(w, id, 19699)
	w.Talk(id, assist.id)
	win, ok := find[*proto.NpcWindow](cl.take())
	if !ok || win.Buttons != BtnYesNo || !strings.Contains(win.Text, "救命恩人") {
		t.Fatalf("有报告应显示放行窗口：%+v", win)
	}
	w.NpcWindowReply(id, assist.id, win.Seq, BtnYes, "")
	ef, ok := find[*proto.EnterFloor](cl.take())
	if !ok || ef.Floor != 5579 {
		t.Fatalf("应按是传到伊尼机场 5579：%+v", ef)
	}
}
