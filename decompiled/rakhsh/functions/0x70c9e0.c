// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.Open
// address: 0x70c9e0
// body: available
// range: 0x70c9e0-0x70cf8f inclusive
// range: 0x70cf91-0x70cfd6 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x70cf8b to 0x41dae0 runtime::runtime.panicdottypeI (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070cb18) */
/* WARNING: Removing unreachable block (ram,0x0070ce42) */
/* Golang function info: {@address 00a62078 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:36
   Golang stacktrace signature: func pxcloud-next/internal/carrier.Open() ??? */

undefined1  [32]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_Open
          (undefined8 param_1,undefined8 param_2,undefined8 param_3,undefined8 param_4,
          undefined8 param_5,undefined8 param_6)

{
  uint8 *extraout_RAX;
  net_IPAddr *laddr;
  net_IPConn *self;
  errors_errorString *peVar1;
  uint64 val;
  error_itab *peVar2;
  pxcloud_next_internal_carrier_rawConn *ppVar3;
  int extraout_RBX;
  int extraout_RCX;
  undefined1 auVar4 [32];
  int extraout_RBX_00;
  undefined8 extraout_RCX_00;
  internal_abi_ITab *piVar8;
  internal_abi_ITab *have;
  undefined1 auVar5 [32];
  undefined1 auVar6 [32];
  undefined1 auVar7 [32];
  int extraout_RSI;
  net_IPConn *self_00;
  uint8 *extraout_RDI;
  int extraout_R8;
  undefined2 extraout_R9W;
  undefined2 extraout_R10W;
  unsafe_Pointer pvVar9;
  string network;
  string format;
  error eVar10;
  string format_00;
  error eVar11;
  string format_01;
  error eVar12;
  multireturn_net_IPConn___error_ mVar13;
  __any a;
  __any a_00;
  __any a_01;
  undefined8 uStack0000000000000008;
  undefined8 uStack0000000000000010;
  undefined8 uStack0000000000000018;
  undefined8 uStack0000000000000020;
  undefined8 uStack0000000000000028;
  undefined8 uStack0000000000000030;
  int local_1a8;
  undefined8 local_1a0;
  error_itab *local_150;
  unsafe_Pointer pvStack_148;
  undefined *local_140;
  uint8 *local_138;
  int iStack_130;
  int local_128;
  uint8 *puStack_120;
  int local_118;
  int iStack_110;
  undefined8 uStack_108;
  undefined8 local_100;
  uint8 *local_f8;
  int iStack_f0;
  int local_e8;
  uint8 *puStack_e0;
  int local_d8;
  int iStack_d0;
  undefined2 local_c8;
  undefined2 local_c6;
  undefined4 uStack_c4;
  internal_abi_Type *local_c0;
  unsafe_Pointer pvStack_b8;
  internal_abi_Type *local_b0;
  undefined *puStack_a8;
  net_IPConn local_a0;
  internal_abi_Type *local_98;
  undefined *puStack_90;
  internal_abi_Type *local_88;
  unsafe_Pointer pvStack_80;
  error_itab *local_78;
  unsafe_Pointer pvStack_70;
  internal_abi_Type *local_68;
  unsafe_Pointer pvStack_60;
  func_uintptr_ local_58;
  error_itab **local_50;
  code *local_48;
  undefined *local_40;
  undefined8 local_38;
  internal_abi_Type **local_30;
  undefined8 local_28;
  undefined8 local_20;
  
  peVar2 = (error_itab *)0x0;
  pvVar9 = (unsafe_Pointer)0x0;
  uStack0000000000000008 = param_1;
  uStack0000000000000018 = param_3;
  uStack0000000000000010 = param_2;
  uStack0000000000000028 = param_5;
  uStack0000000000000020 = param_4;
  uStack0000000000000030 = param_6;
  while (&local_128 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  pxcloud_next_internal_carrier_validateConfig
            (uStack0000000000000008,uStack0000000000000010,uStack0000000000000018,
             uStack0000000000000020,uStack0000000000000028);
  uStack_108 = CONCAT44(uStack_c4,CONCAT22(extraout_R10W,extraout_R9W));
  if (local_1a8 != 0) {
    auVar7._0_16_ = ZEXT816(0);
    auVar7._16_8_ = local_1a8;
    auVar7._24_8_ = local_1a0;
    return auVar7;
  }
  local_138 = extraout_RAX;
  iStack_130 = extraout_RBX;
  local_128 = extraout_RCX;
  puStack_120 = extraout_RDI;
  local_118 = extraout_RSI;
  iStack_110 = extraout_R8;
  local_f8 = extraout_RAX;
  iStack_f0 = extraout_RBX;
  local_e8 = extraout_RCX;
  puStack_e0 = extraout_RDI;
  local_d8 = extraout_RSI;
  iStack_d0 = extraout_R8;
  local_c8 = extraout_R9W;
  local_c6 = extraout_R10W;
  laddr = runtime::runtime_newobject(&net::net_IPAddr___Struct_type.Type);
  (laddr->IP).len = iStack_130;
  (laddr->IP).cap = local_128;
  (laddr->IP).array = local_138;
  network.len = 7;
  network.str = &DAT_00820196;
  mVar13 = net::net_ListenIP(network,laddr);
  pvStack_60 = mVar13.~r1.data;
  self = mVar13.~r0;
  if (mVar13.~r1.tab != (error_itab *)0x0) {
    local_68 = (mVar13.~r1.tab)->Type;
    format.len = 0x18;
    format.str = "open raw TCP carrier: %w";
    a.len = 1;
    a.array = (any *)&local_68;
    a.cap = 1;
    eVar10 = fmt::fmt_errorf(format,a);
    if (eVar10.tab == (error_itab *)0x0) {
      peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar1->s).len = 0x18;
      (peVar1->s).str = "open raw TCP carrier: %w";
      eVar10.data = peVar1;
      eVar10.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    }
    auVar4._24_8_ = eVar10.data;
    auVar4._0_16_ = ZEXT816(0);
    auVar4._16_8_ = eVar10.tab;
    return auVar4;
  }
  pxcloud-next/internal/socketbuffer::pxcloud_next_internal_socketbuffer_ConfigureReceive
            (&net::_net_IPConn__implements__syscall_Conn__itab,self);
  local_98 = &int___Int_type;
  puStack_90 = &DAT_0083a9b8;
  local_100 = extraout_RCX_00;
  local_88 = (internal_abi_Type *)peVar2;
  pvStack_80 = pvVar9;
  local_78 = peVar2;
  pvStack_70 = pvVar9;
  pvStack_80 = runtime::runtime_convT64(val);
  local_88 = &int___Int_type;
  if (extraout_RBX_00 == 0) {
    local_78 = (error_itab *)0x0;
  }
  else {
    local_78 = *(error_itab **)(extraout_RBX_00 + 8);
  }
  pvStack_70 = (unsafe_Pointer)local_100;
  local_48 = pxcloud_next_internal_carrier_Open_Printf_func2;
  local_38 = 0x48;
  local_40 = &DAT_00835d96;
  local_28 = 3;
  local_20 = 3;
  local_30 = &local_98;
  log::log___Logger__output(DAT_00b33da0);
  if ((self->conn).fd == (net_netFD *)0x0) {
    piVar8 = &syscall::syscall_Errno__implements__error__itab;
    have = (runtime_itab *)0x0;
    local_140 = &DAT_0083a988;
    self_00 = (net_IPConn *)0x0;
  }
  else {
    local_a0.conn.fd = (net_conn)(self->conn).fd;
    piVar8 = (internal_abi_ITab *)0x0;
    have = &net::_net_rawConn__implements__syscall_RawConn__itab;
    local_140 = (undefined *)0x0;
    self_00 = &local_a0;
  }
  if (piVar8 != (internal_abi_ITab *)0x0) {
    net::net___conn__Close(&self->conn);
    local_b0 = (internal_abi_Type *)0x0;
    if (piVar8 != (internal_abi_ITab *)0x0) {
      local_b0 = piVar8->Type;
    }
    puStack_a8 = local_140;
    format_01.len = 0x1a;
    format_01.str = "raw TCP socket control: %w";
    a_01.len = 1;
    a_01.array = (any *)&local_b0;
    a_01.cap = 1;
    eVar12 = fmt::fmt_errorf(format_01,a_01);
    if (eVar12.tab == (error_itab *)0x0) {
      peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar1->s).len = 0x1a;
      (peVar1->s).str = "raw TCP socket control: %w";
      eVar12.data = peVar1;
      eVar12.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    }
    auVar6._24_8_ = eVar12.data;
    auVar6._0_16_ = ZEXT816(0);
    auVar6._16_8_ = eVar12.tab;
    return auVar6;
  }
  local_58.F = pxcloud_next_internal_carrier_Open_func1;
  local_50 = &local_150;
  local_150 = peVar2;
  pvStack_148 = pvVar9;
  if (have != &net::_net_rawConn__implements__syscall_RawConn__itab) {
                    /* WARNING: Subroutine does not return */
    runtime::runtime_panicdottypeI
              (have,&net::_net_rawConn___Pointer_type.Type,
               &syscall::syscall_RawConn___Interface_type.Type);
  }
  eVar10 = net::net___rawConn__Control((net_rawConn *)self_00,&local_58);
  local_140 = eVar10.data;
  peVar2 = eVar10.tab;
  if ((peVar2 == (error_itab *)0x0) && (local_150 == (error_itab *)0x0)) {
    ppVar3 = runtime::runtime_newobject(&pxcloud_next_internal_carrier_rawConn___Struct_type.Type);
    ppVar3->socket = self;
    (ppVar3->ep).localIP.array = local_138;
    (ppVar3->ep).localIP.len = iStack_130;
    (ppVar3->ep).localIP.cap = local_128;
    (ppVar3->ep).peerIP.array = puStack_120;
    (ppVar3->ep).peerIP.len = local_118;
    (ppVar3->ep).peerIP.cap = iStack_110;
    (ppVar3->ep).peerIP.cap = iStack_110;
    (ppVar3->ep).localPort = (undefined2)uStack_108;
    (ppVar3->ep).peerPort = uStack_108._2_2_;
    *(undefined4 *)&(ppVar3->ep).field_0x34 = uStack_108._4_4_;
    return ZEXT1632(CONCAT88(ppVar3,&
                                    _pxcloud_next_internal_carrier_rawConn__implements__net_PacketConn__itab
                            ));
  }
  net::net___conn__Close(&self->conn);
  if (peVar2 == (error_itab *)0x0) {
    peVar2 = local_150;
    pvStack_b8 = pvStack_148;
  }
  else {
    pvStack_b8 = local_140;
  }
  local_c0 = (internal_abi_Type *)0x0;
  if (peVar2 != (error_itab *)0x0) {
    local_c0 = peVar2->Type;
  }
  format_00.len = 0x1e;
  format_00.str = "configure raw TCP path MTU: %w";
  a_00.len = 1;
  a_00.array = (any *)&local_c0;
  a_00.cap = 1;
  eVar11 = fmt::fmt_errorf(format_00,a_00);
  if (eVar11.tab == (error_itab *)0x0) {
    peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar1->s).len = 0x1e;
    (peVar1->s).str = "configure raw TCP path MTU: %w";
    eVar11.data = peVar1;
    eVar11.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  }
  auVar5._24_8_ = eVar11.data;
  auVar5._0_16_ = ZEXT816(0);
  auVar5._16_8_ = eVar11.tab;
  return auVar5;
}

