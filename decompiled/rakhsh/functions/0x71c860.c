// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func13
// address: 0x71c860
// body: available
// range: 0x71c860-0x71caa9 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a646b0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:375
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func13() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func13
                (struct___F_uintptr__X0__kcp_UDPSession__X1__tunnel_Config__X2__tunnel_receiveQueue__
                 *_context)

{
  ushort uVar1;
  pxcloud_next_internal_tunnel_receiveQueue *self;
  kcp_UDPSession *pkVar2;
  undefined1 uVar3;
  errors_errorString *peVar4;
  uint len;
  char extraout_BL;
  undefined8 uVar5;
  undefined8 uVar6;
  io_Reader r;
  io_Reader r_00;
  error eVar7;
  error eVar8;
  __uint8 _Var9;
  time_Time tVar10;
  multireturn_int_error_ mVar11;
  __uint8 _Var12;
  __byte buf;
  __byte buf_00;
  uint uStack_48;
  uint local_40;
  uint64 uStack_38;
  int64 local_30;
  time_Location *ptStack_28;
  undefined8 local_20;
  undefined1 uStack_18;
  undefined7 uStack_17;
  pxcloud_next_internal_tunnel_Config *local_10;
  
  uVar5 = 0;
  uVar6 = 0;
  while (&uStack_48 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_10 = _context->X1;
  self = _context->X2;
  pkVar2 = _context->X0;
  _Var9 = runtime::runtime_makeslice(&uint8___Uint8_type,2,2);
  while( true ) {
    r.data = pkVar2;
    r.tab = (io_Reader_itab *)
            &github.com/xtaci/kcp-go/v5::_kcp_UDPSession__implements__io_Reader__itab;
    buf.len = 2;
    buf.array = _Var9.array;
    buf.cap = 2;
    mVar11 = io::io_ReadAtLeast(r,buf,2);
    if (mVar11.~r1.tab != (error_itab *)0x0) {
      return mVar11.~r1;
    }
    uVar1 = *(ushort *)_Var9.array;
    buf_00.cap._0_2_ = uVar1 << 8 | uVar1 >> 8;
    len = (uint)(ushort)buf_00.cap;
    if ((len < 0x14) || (local_10->MTU < (int)len)) {
      peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar4->s).len = 0x1d;
      (peVar4->s).str = &DAT_00828d2d;
      eVar8.data = peVar4;
      eVar8.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
      return eVar8;
    }
    _Var12 = runtime::runtime_makeslice(&uint8___Uint8_type,len,len);
    r_00.data = pkVar2;
    r_00.tab = (io_Reader_itab *)
               &github.com/xtaci/kcp-go/v5::_kcp_UDPSession__implements__io_Reader__itab;
    buf_00.len._0_2_ = (ushort)buf_00.cap;
    buf_00.array = _Var12.array;
    buf_00.len._2_6_ = 0;
    buf_00.cap._2_6_ = 0;
    mVar11 = io::io_ReadAtLeast(r_00,buf_00,len);
    if (mVar11.~r1.tab != (error_itab *)0x0) {
      return mVar11.~r1;
    }
    uVar3 = pxcloud_next_internal_tunnel_classifyLane
                      (_Var12.array,len,len,(local_10->Profile).str,(local_10->Profile).len,
                       local_10->TCPDatagrams);
    if (extraout_BL == '\0') break;
    tVar10 = time::time_Now();
    ptStack_28 = tVar10.loc;
    local_30 = tVar10.ext;
    uStack_38 = tVar10.wall;
    _uStack_18 = CONCAT71((int7)((uint)uVar6 >> 8),uVar3);
    uStack_48 = len;
    local_40 = len;
    local_20 = uVar5;
    pxcloud_next_internal_tunnel___receiveQueue__put(self);
  }
  peVar4 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar4->s).len = 0x1a;
  (peVar4->s).str = &DAT_008276c5;
  eVar7.data = peVar4;
  eVar7.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  return eVar7;
}

