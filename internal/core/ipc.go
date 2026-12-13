package core

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

const maxFrameSize = 64 << 20

type coreError struct { Code string `json:"code"`; Message string `json:"message"` }
type response struct { ID string `json:"id"`; Result json.RawMessage `json:"result"`; Error *coreError `json:"error,omitempty"` }
type request struct { ID string `json:"id,omitempty"`; Method string `json:"method"`; Arguments any `json:"arguments,omitempty"` }

type Client struct {
	conn net.Conn
	writeMu sync.Mutex
	pendingMu sync.Mutex
	pending map[string]chan response
	nextID atomic.Uint64
	done chan struct{}
}

func NewClient(conn net.Conn)*Client{
	c:=&Client{conn:conn,pending:make(map[string]chan response),done:make(chan struct{})}
	go c.readLoop()
	return c
}
func(c *Client)readLoop(){
	defer close(c.done);defer c.failPending()
	for { frame,err:=readFrame(c.conn);if err!=nil{return};var msg response
		if json.Unmarshal(frame,&msg)!=nil||msg.ID==""{continue}
		c.pendingMu.Lock();ch:=c.pending[msg.ID];delete(c.pending,msg.ID);c.pendingMu.Unlock()
		if ch!=nil{ch<-msg}
	}
}
func(c *Client)failPending(){
	c.pendingMu.Lock();defer c.pendingMu.Unlock()
	for id,ch:=range c.pending{delete(c.pending,id);ch<-response{Error:&coreError{Code:"ipc_closed",Message:"Core IPC connection closed"}}}
}
func(c *Client)Call(method string,args any,out any)error{
	id:=fmt.Sprintf("router-%d",c.nextID.Add(1));ch:=make(chan response,1)
	c.pendingMu.Lock();c.pending[id]=ch;c.pendingMu.Unlock()
	payload,err:=json.Marshal(request{ID:id,Method:method,Arguments:args})
	if err!=nil{c.pendingMu.Lock();delete(c.pending,id);c.pendingMu.Unlock();return err}
	c.writeMu.Lock();err=writeFrame(c.conn,payload);c.writeMu.Unlock()
	if err!=nil{c.pendingMu.Lock();delete(c.pending,id);c.pendingMu.Unlock();return err}
	select{
	case msg:=<-ch:
		if msg.Error!=nil{return fmt.Errorf("%s: %s",msg.Error.Code,msg.Error.Message)}
		if out==nil||len(msg.Result)==0||string(msg.Result)=="null"{return nil}
		return json.Unmarshal(msg.Result,out)
	case <-time.After(20*time.Second):
		c.pendingMu.Lock();delete(c.pending,id);c.pendingMu.Unlock();return fmt.Errorf("Core method %s timed out",method)
	case <-c.done:return errors.New("Core IPC connection closed")
	}
}
func(c *Client)Close()error{return c.conn.Close()}
func writeFrame(w io.Writer,data []byte)error{
	if len(data)>maxFrameSize{return fmt.Errorf("IPC frame too large")}
	var hdr [4]byte;binary.LittleEndian.PutUint32(hdr[:],uint32(len(data)))
	if err:=writeAll(w,hdr[:]);err!=nil{return err};return writeAll(w,data)
}
func writeAll(w io.Writer,data []byte)error{for len(data)>0{n,err:=w.Write(data);if err!=nil{return err};if n==0{return io.ErrShortWrite};data=data[n:]};return nil}
func readFrame(r io.Reader)([]byte,error){
	var hdr [4]byte;if _,err:=io.ReadFull(r,hdr[:]);err!=nil{return nil,err}
	n:=binary.LittleEndian.Uint32(hdr[:]);if n>maxFrameSize{return nil,fmt.Errorf("IPC frame too large")}
	data:=make([]byte,int(n));_,err:=io.ReadFull(r,data);return data,err
}
var _ net.Conn
