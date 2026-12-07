// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.(*rawConn).ReadFrom
// address: 0x70d0c0
// body: available
// range: 0x70d0c0-0x70d6c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070d563) */
/* WARNING: Removing unreachable block (ram,0x0070d3f0) */
/* Golang function info: {@address 00a62178 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/raw_linux.go:68
   Golang stacktrace signature: func pxcloud-next/internal/carrier.(*rawConn).ReadFrom(8, struct?
   {8, 8, 8}) ???
   Golang signature [from_rtti_method]: func (*rawConn) ReadFrom([]uint8) (int, net.Addr, error)
   Golang method in type {@address 007fd8e0 *carrier.rawConn} */

multireturn_int_net_Addr_error_
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier___rawConn__ReadFrom
          (pxcloud_next_internal_carrier_rawConn *self,__uint8 param_2)

{
  undefined1 auVar1 [40];
  undefined1 auVar2 [40];
  uint8 *puVar3;
  byte bVar4;
  uint uVar5;
  uint8 *puVar6;
  int iVar7;
  int iVar8;
  int extraout_RBX;
  int iVar9;
  int extraout_RDI;
  bool bVar10;
  error_itab *peVar11;
  unsafe_Pointer pvVar12;
  undefined1 auVar13 [16];
  __uint8 _Var14;
  multireturn_int_net_Addr_error_ mVar15;
  multireturn_int_net_Addr_error_ mVar16;
  multireturn_int_int_int_net_IPAddr___error_ mVar17;
  pxcloud_next_internal_carrier_rawConn *self_spill;
  __uint8 param_2_spill;
  error_itab *local_90;
  undefined *puStack_88;
  error_itab *local_80;
  net_UDPAddr *pnStack_78;
  uint8 *local_70;
  pxcloud_next_internal_carrier_endpoint *local_68;
  uint8 *local_60;
  uint8 *local_58;
  int iStack_50;
  int local_48;
  uint8 *puStack_40;
  int local_38;
  int iStack_30;
  undefined8 local_28;
  code *local_20;
  sync_Mutex *local_18;
  error_itab *local_10;
  
  peVar11 = (error_itab *)0x0;
  pvVar12 = (unsafe_Pointer)0x0;
  while (&local_90 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  LOCK();
  bVar10 = (self->readMu).mu.state == 0;
  if (bVar10) {
    (self->readMu).mu.state = 1;
  }
  UNLOCK();
  local_90 = peVar11;
  puStack_88 = pvVar12;
  local_80 = peVar11;
  pnStack_78 = pvVar12;
  if (!bVar10) {
    local_10 = peVar11;
    internal/sync::internal_sync___Mutex__lockSlow(&(self->readMu).mu);
  }
  local_20 = pxcloud_next_internal_carrier___rawConn__ReadFrom_deferwrap1;
  local_18 = &self->readMu;
  local_10 = (error_itab *)&local_20;
  while( true ) {
    do {
      local_60 = self->readBuffer;
      _Var14.len = 0xffff;
      _Var14.array = local_60;
      _Var14.cap = 0xffff;
      mVar17 = net::net___IPConn__ReadMsgIP(self->socket,_Var14,(__uint8)ZEXT824(0));
      iVar8 = mVar17.~r1;
      uVar5 = mVar17.~r0;
      if (mVar17.~r4.tab != (error_itab *)0x0) {
        local_90 = mVar17.~r4.tab;
        puStack_88 = mVar17.~r4.data;
        local_80 = peVar11;
        pnStack_78 = pvVar12;
        (**(code **)local_10)(*(code **)local_10,iVar8);
        auVar1._24_8_ = puStack_88;
        auVar1._16_8_ = local_90;
        auVar1._8_8_ = pnStack_78;
        auVar1._0_8_ = local_80;
        auVar1._32_8_ = 0;
        return (multireturn_int_net_Addr_error_)(auVar1 << 0x40);
      }
      if (((dword)mVar17.~r2 >> 5 & 1) == 0) {
        if (mVar17.~r3 == (net_IPAddr *)0x0) {
          bVar4 = 1;
        }
        else {
          bVar4 = net::net_IP_Equal((mVar17.~r3)->IP);
          bVar4 = bVar4 ^ 1;
          iVar8 = extraout_RBX;
        }
      }
      else {
        bVar4 = 1;
      }
    } while (bVar4 != 0);
    if (0xffff < uVar5) break;
    local_68 = &self->ep;
    local_58 = (local_68->localIP).array;
    iStack_50 = (self->ep).localIP.len;
    local_48 = (self->ep).localIP.cap;
    puStack_40 = (self->ep).peerIP.array;
    local_38 = (self->ep).peerIP.len;
    iStack_30 = (self->ep).peerIP.cap;
    local_28._0_2_ = (self->ep).localPort;
    local_28._2_2_ = (self->ep).peerPort;
    local_28._4_4_ = *(undefined4 *)&(self->ep).field_0x34;
    auVar13 = pxcloud_next_internal_carrier_parseIPv4
                        (local_58,iStack_50,local_48,puStack_40,local_38,iStack_30,local_28 & 0xffff
                         ,local_28._2_2_,local_60,local_60,uVar5,0xffff);
    iVar9 = auVar13._8_8_;
    if (extraout_RDI == 0) {
      iVar7 = param_2.len;
      if (iVar9 < param_2.len) {
        iVar7 = iVar9;
      }
      if (auVar13._0_8_ != param_2.array) {
        runtime::runtime_memmove(param_2.array,auVar13._0_8_);
      }
      if (iVar9 == iVar7) {
        local_58 = (local_68->localIP).array;
        iStack_50 = (local_68->localIP).len;
        local_48 = (local_68->localIP).cap;
        local_70 = (local_68->peerIP).array;
        iVar8 = (local_68->peerIP).len;
        iStack_30 = (local_68->peerIP).cap;
        local_28._0_2_ = local_68->localPort;
        local_28._2_2_ = local_68->peerPort;
        local_28._4_4_ = *(undefined4 *)&local_68->field_0x34;
        puStack_40 = local_70;
        local_38 = iVar8;
        if (iVar8 == 0) {
          puVar6 = (uint8 *)0x0;
          _Var14.len = 0;
          _Var14.cap = 0;
        }
        else {
          _Var14 = runtime::runtime_growslice((unsafe_Pointer)0x0,iVar8,0,iVar8,&uint8___Uint8_type)
          ;
          _Var14.cap = _Var14.cap;
          _Var14.len = _Var14.len;
          puVar6 = _Var14.array;
        }
        puVar3 = local_70;
        local_70 = puVar6;
        runtime::runtime_memmove(puVar6,puVar3,iVar8);
        pnStack_78 = runtime::runtime_newobject(&net::net_UDPAddr___Struct_type.Type);
        (pnStack_78->IP).len = _Var14.len;
        (pnStack_78->IP).cap = _Var14.cap;
        (pnStack_78->IP).array = local_70;
        pnStack_78->Port = local_28 >> 0x10 & 0xffff;
        local_80 = (error_itab *)&net::_net_UDPAddr__implements__net_Addr__itab;
        local_90 = peVar11;
        puStack_88 = pvVar12;
        (**(code **)local_10)();
        mVar16.~r2.data = puStack_88;
        mVar16.~r2.tab = local_90;
        mVar16.~r1.tab = (net_Addr_itab *)local_80;
        mVar16.~r0 = iVar7;
        mVar16.~r1.data = pnStack_78;
        return mVar16;
      }
      local_58 = (local_68->localIP).array;
      iStack_50 = (local_68->localIP).len;
      local_48 = (local_68->localIP).cap;
      local_70 = (local_68->peerIP).array;
      iVar8 = (local_68->peerIP).len;
      iStack_30 = (local_68->peerIP).cap;
      local_28._0_2_ = local_68->localPort;
      local_28._2_2_ = local_68->peerPort;
      local_28._4_4_ = *(undefined4 *)&local_68->field_0x34;
      puStack_40 = local_70;
      local_38 = iVar8;
      if (iVar8 == 0) {
        puVar6 = (uint8 *)0x0;
        _Var14.len = 0;
        _Var14.cap = 0;
      }
      else {
        _Var14 = runtime::runtime_growslice((unsafe_Pointer)0x0,iVar8,0,iVar8,&uint8___Uint8_type);
        _Var14.cap = _Var14.cap;
        _Var14.len = _Var14.len;
        puVar6 = _Var14.array;
      }
      puVar3 = local_70;
      local_70 = puVar6;
      runtime::runtime_memmove(puVar6,puVar3,iVar8);
      pnStack_78 = runtime::runtime_newobject(&net::net_UDPAddr___Struct_type.Type);
      (pnStack_78->IP).len = _Var14.len;
      (pnStack_78->IP).cap = _Var14.cap;
      (pnStack_78->IP).array = local_70;
      pnStack_78->Port = local_28 >> 0x10 & 0xffff;
      local_80 = (error_itab *)&net::_net_UDPAddr__implements__net_Addr__itab;
      local_90 = (error_itab *)PTR__errors_errorString__implements__error__itab_00b25a00;
      puStack_88 = PTR_gostr_short_buffer_00b25a08;
      (**(code **)local_10)();
      mVar15.~r2.data = puStack_88;
      mVar15.~r2.tab = local_90;
      mVar15.~r1.tab = (net_Addr_itab *)local_80;
      mVar15.~r0 = iVar7;
      mVar15.~r1.data = pnStack_78;
      return mVar15;
    }
  }
  runtime::runtime_panicBounds(uVar5,iVar8,0xffff);
  runtime::runtime_deferreturn();
  auVar2._24_8_ = puStack_88;
  auVar2._16_8_ = local_90;
  auVar2._8_8_ = pnStack_78;
  auVar2._0_8_ = local_80;
  auVar2._32_8_ = 0;
  return (multireturn_int_net_Addr_error_)(auVar2 << 0x40);
}

