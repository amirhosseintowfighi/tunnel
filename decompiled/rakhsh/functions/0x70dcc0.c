// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*rawConn).LocalAddr
// address: 0x70dcc0
// body: available
// range: 0x70dcc0-0x70ddc5 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070dd89) */
/* Golang function info: {@address 00a62390 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:144
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*rawConn).LocalAddr(8) ???
   Golang signature [from_rtti_method]: func (*rawConn) LocalAddr() net.Addr
   Golang method in type {@address 007fd8e0 *carrier.rawConn} */

net_Addr pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___rawConn__LocalAddr
                   (pxcloud_next_internal_carrier_rawConn *self)

{
  uint8 *puVar1;
  int newLen;
  uint uVar2;
  uint8 *puVar3;
  net_UDPAddr *pnVar4;
  int iVar5;
  int iVar6;
  net_Addr nVar7;
  __uint8 _Var8;
  undefined1 uStack0000000000000000;
  pxcloud_next_internal_carrier_rawConn *self_spill;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  puVar1 = (self->ep).localIP.array;
  newLen = (self->ep).localIP.len;
  uVar2._0_2_ = (self->ep).localPort;
  uVar2._2_2_ = (self->ep).peerPort;
  uVar2._4_4_ = *(undefined4 *)&(self->ep).field_0x34;
  if (newLen == 0) {
    puVar3 = (uint8 *)0x0;
    iVar5 = 0;
    iVar6 = 0;
  }
  else {
    _Var8 = runtime::runtime_growslice((unsafe_Pointer)0x0,newLen,0,newLen,&uint8___Uint8_type);
    iVar5 = _Var8.cap;
    iVar6 = _Var8.len;
    puVar3 = _Var8.array;
  }
  runtime::runtime_memmove(puVar3,puVar1,newLen);
  pnVar4 = runtime::runtime_newobject(&net::net_UDPAddr___Struct_type.Type);
  (pnVar4->IP).len = iVar6;
  (pnVar4->IP).cap = iVar5;
  (pnVar4->IP).array = puVar3;
  pnVar4->Port = uVar2 & 0xffff;
  nVar7.data = pnVar4;
  nVar7.tab = (net_Addr_itab *)&net::_net_UDPAddr__implements__net_Addr__itab;
  return nVar7;
}

