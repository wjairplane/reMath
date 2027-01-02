"""Replay independent stylus traces, including an enclosing lasso, without a tablet."""
import os
import struct
import subprocess as sp
import tempfile
from pathlib import Path
from time import sleep

# Points manually drawn in a 40 by 60 box, with a gap between symbols.
chars = {
    "0":[[(17,1),(6,7),(1,23),(2,42),(8,55),(22,60),(36,49),(40,27),(35,7),(19,1)]],
    "1":[[(12,14),(22,2),(21,59)]],
    "2":[[(0,10),(6,3),(15,0),(28,2),(36,10),(36,18),(28,28),(2,57),(39,56)]],
    "3":[[(0,6),(14,0),(27,2),(36,12),(32,22),(20,29),(32,32),(39,44),(33,54),(18,60),(2,55)]],
    "4":[[(27,0),(0,42),(39,40)],[(28,0),(28,60)]],
    "5":[[(39,0),(5,1),(2,28),(17,22),(32,25),(40,39),(31,54),(15,59),(0,54)]],
    "6":[[(34,0),(16,11),(5,24),(2,42),(10,56),(22,60),(36,54),(39,40),(32,31),(19,29),(4,38)]],
    "7":[[(0,2),(38,1),(14,59)]],
    "8":[[(20,29),(4,17),(5,7),(18,0),(32,4),(35,17),(19,30),(2,44),(9,57),(25,60),(39,51),(36,42),(20,29)]],
    "9":[[(37,23),(25,31),(9,30),(1,18),(4,7),(15,1),(31,2),(39,12),(32,59)]],
    "+":[[(0,30),(40,29)],[(21,10),(19,50)]],
    "-":[[(2,31),(37,30)]],
    "*":[[(0,10),(40,51)],[(38,10),(0,50)]],
    "/":[[(39,0),(1,58)]],
    "(":[[(30,0),(18,8),(10,30),(12,48),(26,60)]],
    ")":[[(10,0),(22,10),(30,30),(25,47),(10,60)]],
    "÷":[[(20,12),(21,13)],[(0,30),(40,30)],[(20,47),(21,48)]],
    ".":[[(12,57),(13,59)]]
}

def sample(expression,reverse=False,slant=0,pitch=60):
    lines = [[(x+300+pitch*i+int((60-y)*slant),y+450) for x,y in line]
             for i,c in enumerate(expression) for line in chars[c]]
    if reverse: lines=[line[::-1] for line in lines[::-1]]
    w=(len(expression)-1)*pitch+40+int(60*slant)
    count=len(lines)
    lines.append([(270,410),(340+w,411),(340+w,539),(265,540),(270,410)])
    return events_for(lines),["300","450",str(w),"60",str(count)]

def events_for(lines):
    events=[]
    for line in lines:
        events.append((1,330,1))
        for a,b in zip(line,line[1:]):
            for j in range(11):
                x,y=[int((u*(10-j)+v*j)/10) for u,v in zip(a,b)]
                events.extend([(3,0,round((1871-y)*20966/1871)),
                               (3,1,round(x*15725/1403)),(3,24,1100),(0,0,0)])
        events.extend([(1,330,0),(3,24,0),(0,0,0)])
    return events

for expr in ["2+3","4*5","9-6","8/2","10+7","1.5+2","0123456789"]:
    events,args=sample(expr)
    data="".join("%d %d %d\n"%e for e in events)
    for cmd in [["build/host"]]+([[os.environ["QEMU_ARM"],"build/pen"]] if os.getenv("QEMU_ARM") else []):
        text=sp.check_output(cmd+["--replay"]+args,input=data,text=True).strip()
        print(expr,text)
        assert text==expr,(expr,text)
for expr,slant,pitch in [("12*34",0,60),("(5+3)*2",0,60),("8÷2",0,60),
                         ("100-25",0,38),("3.14+2.5",0.18,60),("2+3",0.3,60)]:
    events,args=sample(expr,True,slant,pitch)
    data="".join("%d %d %d\n"%e for e in events)
    for cmd in [["build/host"]]+([[os.environ["QEMU_ARM"],"build/pen"]] if os.getenv("QEMU_ARM") else []):
        text=sp.check_output(cmd+["--replay"]+args,input=data,text=True).strip()
        assert text==expr.replace("÷","/"),(expr,text)
# Synthetic replay of each tablet report, with varied spacing and cap height.
def layout_cases(binary):
    expressions = "2³ 5² 10² 3²+4² 2⁻² 7² 9³ 2¹⁰ (2+3)² 2³+5² 10⁻³ 2²*3³ 2+3 8-3 24÷6 123+456 37+53 6*8 2-2 22+22 1.5+2 (2+3)*4"
    raised = dict(zip("⁰¹²³⁻","0123-"))
    # Pitch, superscript top and scale, slant, parenthesis width.
    layouts = [(52,426,.5,0,1), (38,446,.55,0,1), (47,441,.38,0,1),
               (46,450,.60,0,1), (42,430,.48,.22,1), (35,428,.52,0,1),
               (48,426,.46,0,.45)]
    for pitch,top,scale,slant,arc in layouts:
        for expression in expressions.split():
            x,small,expected,lines = 300,False,"",[]
            for c in expression:
                if c in raised and not small:
                    expected += "^"
                    x -= 7
                small = c in raised
                label = raised.get(c,c)
                expected += label.replace("÷","/")
                factor = scale if small else 1
                y = top if small else 450
                width = arc if label in "()" else 1
                for stroke in chars[label]:
                    lines.append([(x+round((a*width+(60-b)*slant)*factor),
                                   y+round(b*factor)) for a,b in stroke])
                x += round(pitch*factor)
            data = "".join("%d %d %d\n"%e for e in events_for(lines))
            result = sp.check_output(binary+["--replay","300","420",str(x-280),"100",str(len(lines))],
                                     input=data,text=True).strip()
            assert result == expected,(pitch,expression,result)

layout_cases(["build/host"])
if os.getenv("QEMU_ARM"):
    layout_cases([os.environ["QEMU_ARM"],"build/pen"])
print("154 synthetic layout cases passed")

# Tight spacing, low superscripts and short feet, including reverse pen direction.
short_two=[[(0,2),(8,0),(24,6),(29,16),(26,27),(1,56),(16,59)]]
for expr,expected in [("2³","2^3"),("5²","5^2"),("10²","10^2"),
                      ("3²+4²","3^2+4^2"),("2⁻²","2^-2"),("2-2","2-2"),
                      ("(2)","(2)"),("24÷6","24/6"),("123+456","123+456")]:
    for reverse in (False, True):
        lines=[]
        x=300
        last_small=False
        for c in expr:
            small=c in "²³⁻"
            label={"²":"2","³":"3","⁻":"-"}.get(c,c)
            if small and not last_small:
                x-=20
            scale=.5 if small else 1
            top=434 if small else 450
            for line in (short_two if label == "2" and "^" in expected else chars[label]):
                lines.append([(x+round(a*scale),top+round(b*scale))
                              for a,b in (line[::-1] if reverse else line)])
            x+=26 if small else 52
            last_small=small
        data="".join("%d %d %d\n"%e for e in events_for(lines))
        for cmd in [["build/host"]]+([[os.environ["QEMU_ARM"],"build/pen"]] if os.getenv("QEMU_ARM") else []):
            text=sp.check_output(cmd+["--replay","300","430",str(x-300),"80",str(len(lines))],input=data,text=True).strip()
            assert text==expected,(expr,reverse,text)
# Independently position raised digits. Lower, small digits must stay on the baseline.
for expr,expected in [("2³","2^3"),("2⁻³","2^-3"),("2-3","2-3"),("3²+4²","3^2+4^2"),("2¹⁰","2^10"),
                      ("(2+3)²","(2+3)^2"),("2s+4","23+4"),("2³4","2^3?"),(")2","?2")]:
    lines=[]
    x=300
    for c in expr:
        small=c in "¹⁰²³s⁻"
        top=480 if c=="s" else 426 if small else 450
        label=c.translate(str.maketrans("¹⁰²³s⁻","10233-"))
        scale=0.5 if small else 1
        lines.extend([[(x+round(a*scale),top+round(b*scale)) for a,b in line] for line in chars[label]])
        x+=32 if small else 52
    data="".join("%d %d %d\n"%e for e in events_for(lines))
    for cmd in [["build/host"]]+([[os.environ["QEMU_ARM"],"build/pen"]] if os.getenv("QEMU_ARM") else []):
        text=sp.check_output(cmd+["--replay","300","426",str(x-300),"84",str(len(lines))],input=data,text=True).strip()
        assert text==expected,(expr,text)
# A two-item selection previously truncated 2+3 to the final two contacts, "13".
events, args = sample("2+3")
data = "".join("%d %d %d\n" % e for e in events)
for count in (0, 1, 2, 3, 4, 5):
    for cmd in [["build/host"]]+([[os.environ["QEMU_ARM"],"build/pen"]] if os.getenv("QEMU_ARM") else []):
        assert sp.check_output(cmd+["--replay", *args[:-1], str(count)], input=data,text=True).strip()=="2+3"
for invalid in ("", "-", ".","-1-","1.2.3","1.00001","123456789","2+3"):
    assert sp.run(["build/host","--simulate","211","272",invalid]).returncode==2
for answer in ["5","-12","100.25","12345678","0.0001"]:
    trace=sp.check_output(["build/host","--simulate","211","272",answer],text=True)
    if os.getenv("QEMU_ARM"):
        assert sp.check_output([os.environ["QEMU_ARM"],"build/pen","--simulate","211","272",answer],text=True)==trace
    assert trace.count("\n1 330 1\n") == trace.count("\n1 330 0\n") >= len(answer)
    for row in trace.splitlines():
        t,c,v=map(int,row.split())
        if t==3 and c==0: assert 271<=1871-v*1871/20966<=363
        if t==3 and c==1: assert 210<=v*1403/15725<=334

# Exercise fork, socket lifecycle and binary input_event decoding with a pipe.
with tempfile.TemporaryDirectory() as d:
    src=Path(d)/"mock.c"
    binary=Path(d)/"mock"
    src.write_text('#define main pen_main\n#include "pen.c"\n#undef main\nint main(void){return start_reader(dup(0));}\n')
    flags=["cc","-Isrc",f'-DDIGITS="{d}/digits"',f'-DINK_SOCKET="{d}/ink.sock"']
    sp.run(flags+[str(src),"-o",str(binary)],check=True)
    client=Path(d)/"client"
    sp.run(flags+["src/pen.c","-o",str(client)],check=True)
    reader=sp.Popen([binary],stdin=sp.PIPE)
    assert reader.wait(timeout=2)==0
    events,args=sample("2+3")
    reader.stdin.write(b"".join(struct.pack("@llHHi",0,0,*e) for e in events))
    reader.stdin.flush()
    sleep(.1)
    result=sp.run([client,"--recognize",*args[:-1],"2"],capture_output=True,text=True,check=True)
    assert result.stdout.strip()=="2+3" and result.stderr.strip()=="2,4,3"
    reader.stdin.close()
    assert not (Path(d)/"ink.sock").exists()
    reader=sp.Popen([binary],stdin=sp.PIPE)
    assert reader.wait(timeout=2)==0
    sp.run([client,"--stop"],check=True)
    reader.stdin.close()
    assert not (Path(d)/"ink.sock").exists()
    # A noisy, previously uncertain 3. Save a single normalized example,
    # then vary the trace and direction and verify learning in a new process.
    original_three = chars["3"]
    chars["3"]=[[(0,10),(8,-4),(29,3),(38,15),(34,26),(17,24),
                 (31,26),(38,49),(33,51),(14,66),(5,52)]]
    events,args=sample("2+3")
    reader=sp.Popen([binary],stdin=sp.PIPE)
    assert reader.wait(timeout=2)==0
    reader.stdin.write(b"".join(struct.pack("@llHHi",0,0,*e) for e in events))
    reader.stdin.flush()
    sleep(.1)
    output=sp.check_output([client,"--review",*args],text=True).splitlines()
    reader.stdin.close()
    assert output[0]=="2+?" and len(output[3])==441 and output[2]=="-",output[0]
    profile=Path(d)/"digits"
    assert not profile.exists()
    assert sp.run([client,"--learn","3","-"]).returncode==2
    chars["3"][0][3]=(37,15)
    events,args=sample("2+3",True)
    def replay():
        return sp.check_output([client,"--replay",*args],
            input="".join("%d %d %d\n"%e for e in events),text=True).strip()
    before=replay()
    assert before!="2+3",before
    sp.run([client,"--learn","3",output[3]],check=True)
    assert profile.stat().st_mode & 0o077 == 0
    assert replay()=="2+3"
    profile.unlink()
    assert replay()==before
    print("Personal sample improved",before,"to 2+3 on varied replay")
    def practice(row, skip=None, cross=False):
        lines=[[(x+136+84*i,y+520+320*row) for x,y in line]
               for i,c in enumerate("0123456789+-*÷") if i!=skip for line in chars[c]]
        if cross: lines.append([(180,530),(220,560)])
        proc=sp.Popen([binary],stdin=sp.PIPE)
        assert proc.wait(timeout=2)==0
        # Keep pipe writes atomic and aligned like evdev records.
        batch=events_for(lines)
        for i in range(0,len(batch),64):
            chunk=b"".join(struct.pack("@llHHi",0,0,*e) for e in batch[i:i+64])
            assert os.write(proc.stdin.fileno(),chunk)==len(chunk)
        proc.stdin.flush()
        sleep(.1)
        response=sp.check_output([client,"--row",str(row)],text=True).strip()
        proc.stdin.close()
        return response
    rows=Path(d)/"digits.rows"
    assert practice(0,skip=2)=="retry 2" and not rows.exists()
    assert practice(0)=="saved"
    stored=rows.read_bytes()
    assert len(stored)==441*14*4 and rows.stat().st_mode & 0o077 == 0
    assert all(any(stored[441*i:441*(i+1)]) for i in range(14))
    assert replay()=="2+3"
    assert practice(0,cross=True)=="border 0" and rows.read_bytes()==stored
    for i in range(1,4):
        assert practice(i)=="saved"
    assert all(any(rows.read_bytes()[441*i:441*(i+1)]) for i in range(56))
    for expr in ["2+3","8÷2","4*5","9-6","0123456789"]:
        events,args=sample(expr)
        assert replay()==expr.replace("÷","/"),(expr,replay())
    # Reproduce a mislabeled calibration cell. A deliberate correction
    # should win over an exact calibration hit for the same ink.
    grid = rows.read_bytes()
    swapped = bytearray(grid)
    for row in range(4):
        a,b = (14*row+3)*441,(14*row+8)*441
        swapped[a:a+441],swapped[b:b+441] = grid[b:b+441],grid[a:a+441]
    rows.write_bytes(swapped)
    chars["3"][0][3]=(38,15)
    events,args=sample("2+3")
    assert replay()=="2+8"
    sp.run([client,"--learn","3",output[3]],check=True)
    assert replay()=="2+3"
    rows.write_bytes(grid)
    chars["3"] = original_three
    layout_cases([client])
    print("Four calibration rows, invalid cells, persistence and recognition passed")
print("Recognition, output geometry and one-shot reader passed")
