package mulp
import (
  "unicode"
)

type Prop struct{Name string; Value string}

type Tag struct{
  Name, InnerText string
  Props []Prop
  Children []Tag
  Type byte 
}

type MULD struct{Data []Tag}

func getProps(src string)[]Prop{
  n,v,q, props := "", "", 0, make([]Prop,0)
  for _,c:=range src {
	if c=='"'  {q+=1}
	if q==1 && c!='"' {v+=string(c)}
	if q==2 {q, n = 0, ""}
	if q==0 && c!='=' && c!='/'  && !unicode.IsSpace(c) {n+=string(c)}
	if q==0 && len(n)>0 && (c=='=' || unicode.IsSpace(c)) {
	  if len(v)>0 {props[len(props)-1].Value, v, n = v, "", ""; continue}
	  props, n = append(props, Prop{Name:n}), ""
	}
  }
 return props
}

func strip(src string)string{
  e := 0
  for i:=len(src)-1; src[i]!='<' && i>0; i-- {e=i}
  return src[:len(src)-(e+1)]
}

func printProps(name string, value string)string{
  prop := " "+name+` = "`+value+`"`
  if len(value)==0 {prop = " "+name}
  return prop
}

func Parse(src *string) []Tag {
  var currentTag, lastTag, content, props string
  n, p, cnt, nc, f, l :=  false, false, 0, 0, rune(0), rune(0)
  var data []Tag
  *src+=" "
  for _,c:=range *src {
	if c=='>' {
	  cnt+=1
	  sn:= bool(lastTag==currentTag) 
	  if f!='/' && sn {nc+=1}
	  if f=='/' && sn {nc-=1}
	  if cnt==1 && (l =='/' || f=='!')  {
		content, props, cnt =  "", props+" ", 0
		data = append(data,Tag{Name:currentTag,Props:getProps(props),Type:1})
		props =  ""
	  }
	  if cnt>2 && nc==0 {
		content, props = content+">", props+" "
		data = append(data,Tag{Name:currentTag,Props:getProps(props),Type:3, Children:Parse(&content)})
		content, props, cnt =  "", "", 0
	  }
	  if cnt==2 && nc==0 {
		content, props = content[:len(content) - len(lastTag) - 1], props+" "
		data = append(data,Tag{Name:currentTag,InnerText:strip(content),Props:getProps(props),Type:2})
		content, props, cnt =  "", "", 0
	  }
	  if cnt==1 {lastTag, currentTag, nc, n, p  = currentTag, "", 1, false, false; continue}
	  currentTag, n,  p  = "", false, false
	}
	if cnt==0 && p {props+=string(c)}
	if n && c==' ' {p = true}
	if c=='<' {f, n = 0, true}
	if n && !p && c!='/' && c!='<' && !unicode.IsSpace(c) {currentTag+=string(c)}
	if cnt>=1 {content+=string(c)}
	if n && !p && (c=='/' || c=='!') {f = c}
	if !unicode.IsSpace(c) {l = c}
  }
  return data
}

func Stringify(data *[]Tag)string{
  res,lb := "","\n"
  for _,v:= range *data{
	if v.Type==1 {
	  res+="  " + "<" + v.Name
	  for _,p:=range v.Props {res+= printProps(p.Name,p.Value)}
	  res+="/>"+lb
	}
	if v.Type==2 {
	  res+="  " + "<" + v.Name
	  for _,p:=range v.Props {res+= printProps(p.Name,p.Value)}
	  res+=">"+v.InnerText+"</"+v.Name+">"+lb
	}
	if(v.Type==3){
	  res+="  " + "<" + v.Name
	  for _,p:=range v.Props {res+= printProps(p.Name,p.Value)}
	  res+=">"+lb
	  children, newChildren := Stringify(&v.Children), "  "  
	  for _,c:= range children {
		newChildren+=string(c)
		if c=='\n' {newChildren+="  "}
	  }
	  res+=newChildren+"</"+v.Name+">"+lb
	}
  }
  return res
}

