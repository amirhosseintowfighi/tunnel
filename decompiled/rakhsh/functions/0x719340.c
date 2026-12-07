// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.(*muxPC).ReadFrom
// address: 0x719340
// body: available
// range: 0x719340-0x719704 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a641b0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:162
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.(*muxPC).ReadFrom(8, struct? {8,
   8, 8}) ???
   Golang signature [from_rtti_method]: func (*muxPC) ReadFrom([]uint8) (int, net.Addr, error)
   Golang method in type {@address 007f2640 *tunnel.muxPC} */

multireturn_int_net_Addr_error_
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel___muxPC__ReadFrom
          (pxcloud_next_internal_tunnel_muxPC *self,__uint8 param_2)

{
  sync_Mutex *psVar1;
  sdword sVar2;
  void *self_00;
  Done *pDVar3;
  undefined1 auVar4 [24];
  uint64 uVar5;
  <_chan_time_Time prVar6;
  time_Duration d;
  time_Timer *ptVar7;
  <_chan_struct___ prVar8;
  int iVar9;
  int iVar10;
  pxcloud_next_internal_tunnel_muxPC *extraout_RAX;
  int iVar11;
  int extraout_RCX;
  internal_sync_Mutex *self_01;
  error_itab *peVar12;
  uint8 *puVar13;
  undefined1 *puVar14;
  undefined1 *unaff_RBP;
  undefined1 *puVar15;
  int iVar16;
  int extraout_RDI;
  int64 iVar17;
  undefined *puVar18;
  time_Location *ptVar19;
  int iVar20;
  bool bVar21;
  undefined8 uVar22;
  undefined8 uVar23;
  any e;
  time_Time t;
  multireturn_int_net_Addr_error_ mVar24;
  multireturn_int_net_Addr_error_ mVar25;
  multireturn_int_net_Addr_error_ mVar26;
  multireturn_int_net_Addr_error_ mVar27;
  multireturn_int_bool_ mVar28;
  pxcloud_next_internal_tunnel_muxPC *self_spill;
  __uint8 param_2_spill;
  
  iVar16 = param_2.cap;
  iVar11 = param_2.len;
  puVar13 = param_2.array;
  uVar22 = 0;
  uVar23 = 0;
code_r0x00719340:
  puVar14 = (undefined1 *)register0x00000020;
  puVar15 = unaff_RBP;
  if (CURRENT_G.stackguard0 < (undefined1 *)((int)register0x00000020 + -0x88)) {
    puVar15 = (undefined1 *)((int)register0x00000020 + -8);
    *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
    puVar14 = (undefined1 *)((int)register0x00000020 + -0x108);
    *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + 8) = self;
    *(int *)((int)register0x00000020 + 0x18) = iVar11;
    *(uint8 **)((int)register0x00000020 + 0x10) = puVar13;
    do {
      self_01 = &(self->mu).mu;
      LOCK();
      bVar21 = (self->mu).mu.state == 0;
      if (bVar21) {
        (self->mu).mu.state = 1;
      }
      UNLOCK();
      if (!bVar21) {
        *(internal_sync_Mutex **)((int)register0x00000020 + -0x90) = self_01;
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x7193b9;
        internal/sync::internal_sync___Mutex__lockSlow(self_01);
        self_01 = *(internal_sync_Mutex **)((int)register0x00000020 + -0x90);
        self = *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + 8);
      }
      uVar5 = (self->readDeadline).wall;
      iVar17 = (self->readDeadline).ext;
      ptVar19 = (self->readDeadline).loc;
      *(chan_struct___ *)((int)register0x00000020 + -0x78) = self->changed;
      LOCK();
      psVar1 = &self->mu;
      sVar2 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      if (sVar2 != 1) {
        *(time_Location **)((int)register0x00000020 + -0x68) = ptVar19;
        *(uint64 *)((int)register0x00000020 + -0xa8) = uVar5;
        *(int64 *)((int)register0x00000020 + -0xb0) = iVar17;
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x719425;
        internal/sync::internal_sync___Mutex__unlockSlow(self_01);
        uVar5 = *(uint64 *)((int)register0x00000020 + -0xa8);
        self = *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + 8);
        iVar17 = *(int *)((int)register0x00000020 + -0xb0);
        ptVar19 = *(time_Location **)((int)register0x00000020 + -0x68);
      }
      if ((uVar5 == 0) && (iVar17 == 0)) {
        prVar6 = (<_chan_time_Time)0x0;
        ptVar7 = (time_Timer *)0x0;
      }
      else {
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x71947b;
        t.ext = iVar17;
        t.wall = uVar5;
        t.loc = ptVar19;
        d = time::time_Until(t);
        if (d < 1) {
          auVar4 = ZEXT824(0);
          mVar27.~r2.data = DAT_00b343c8;
          mVar27.~r2.tab = DAT_00b343c0;
          mVar27.~r0 = auVar4._0_8_;
          mVar27.~r1.tab = (net_Addr_itab *)auVar4._8_8_;
          mVar27.~r1.data = (unsafe_Pointer)auVar4._16_8_;
          return mVar27;
        }
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x71948e;
        ptVar7 = time::time_NewTimer(d);
        prVar6 = ptVar7->C;
        self = *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + 8);
      }
      *(<_chan_time_Time *)((int)register0x00000020 + -0xa0) = prVar6;
      *(time_Timer **)((int)register0x00000020 + -0x98) = ptVar7;
      *(chan___uint8 *)((int)register0x00000020 + -0x70) = self->incoming;
      *(undefined8 *)((int)register0x00000020 + -0x20) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x18) = uVar22;
      *(undefined8 *)((int)register0x00000020 + -0x10) = uVar23;
      self_00 = (self->ctx).data;
      pDVar3 = ((self->ctx).tab)->Done;
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x7194d7;
      prVar8 = (*pDVar3)(self_00);
      *(undefined8 *)((int)register0x00000020 + -0x60) = uVar22;
      *(undefined8 *)((int)register0x00000020 + -0x58) = uVar23;
      *(undefined8 *)((int)register0x00000020 + -0x50) = uVar22;
      *(undefined8 *)((int)register0x00000020 + -0x48) = uVar23;
      *(undefined8 *)((int)register0x00000020 + -0x40) = uVar22;
      *(undefined8 *)((int)register0x00000020 + -0x38) = uVar23;
      *(undefined8 *)((int)register0x00000020 + -0x30) = uVar22;
      *(undefined8 *)((int)register0x00000020 + -0x28) = uVar23;
      *(undefined8 *)((int)register0x00000020 + -0x30) =
           *(undefined8 *)((int)register0x00000020 + -0x70);
      *(undefined1 **)((int)register0x00000020 + -0x28) =
           (undefined1 *)((int)register0x00000020 + -0x20);
      *(<_chan_struct___ *)((int)register0x00000020 + -0x40) = prVar8;
      *(undefined8 *)((int)register0x00000020 + -0x50) =
           *(undefined8 *)((int)register0x00000020 + -0xa0);
      *(undefined8 *)((int)register0x00000020 + -0x60) =
           *(undefined8 *)((int)register0x00000020 + -0x78);
      *(undefined8 *)((int)register0x00000020 + -0x110) = 0x719558;
      mVar28 = runtime::runtime_selectgo
                         ((runtime_scase *)((int)register0x00000020 + -0x60),
                          (uint16 *)((int)register0x00000020 + -0xd8),(uintptr *)0x0,0,4,true);
      iVar9 = mVar28.~r0;
      if (iVar9 == 0) {
        iVar9 = 0;
        iVar20 = 0;
        peVar12 = (error_itab *)0x0;
        puVar18 = (undefined *)0x0;
      }
      else if (iVar9 == 1) {
        iVar9 = 0;
        iVar20 = 0;
        peVar12 = DAT_00b343c0;
        puVar18 = DAT_00b343c8;
      }
      else if (iVar9 == 2) {
        iVar9 = 0;
        iVar20 = 0;
        peVar12 = (error_itab *)PTR_internal_poll_errNetClosing__implements__error__itab_00b25e00;
        puVar18 = PTR_DAT_00b25e08;
      }
      else {
        iVar9 = *(int *)((int)register0x00000020 + -0x20);
        iVar20 = *(int *)((int)register0x00000020 + -0x18);
        peVar12 = (error_itab *)0x0;
        puVar18 = (undefined *)0x0;
      }
      ptVar7 = *(time_Timer **)((int)register0x00000020 + -0x98);
      if (ptVar7 != (time_Timer *)0x0) {
        if (ptVar7->initTimer == false) goto LAB_007196be;
        *(undefined **)((int)register0x00000020 + -0x88) = puVar18;
        *(error_itab **)((int)register0x00000020 + -200) = peVar12;
        *(int *)((int)register0x00000020 + -0x80) = iVar9;
        *(int *)((int)register0x00000020 + -0xc0) = iVar20;
        *(undefined8 *)((int)register0x00000020 + -0x110) = 0x7195ef;
        time::time_stopTimer(ptVar7);
        peVar12 = *(error_itab **)((int)register0x00000020 + -200);
        puVar18 = *(undefined **)((int)register0x00000020 + -0x88);
        iVar9 = *(int *)((int)register0x00000020 + -0x80);
        iVar20 = *(int *)((int)register0x00000020 + -0xc0);
      }
      if (peVar12 != (error_itab *)0x0) {
        auVar4 = ZEXT824(0);
        mVar26.~r2.data = puVar18;
        mVar26.~r2.tab = peVar12;
        mVar26.~r0 = auVar4._0_8_;
        mVar26.~r1.tab = (net_Addr_itab *)auVar4._8_8_;
        mVar26.~r1.data = (unsafe_Pointer)auVar4._16_8_;
        return mVar26;
      }
      if (iVar9 != 0) {
        iVar10 = *(int *)((int)register0x00000020 + 0x18);
        if (iVar10 < iVar20) {
          auVar4 = ZEXT824(0);
          mVar25.~r2.data = PTR_gostr_short_buffer_00b25a08;
          mVar25.~r2.tab = (error_itab *)PTR__errors_errorString__implements__error__itab_00b25a00;
          mVar25.~r0 = auVar4._0_8_;
          mVar25.~r1.tab = (net_Addr_itab *)auVar4._8_8_;
          mVar25.~r1.data = (unsafe_Pointer)auVar4._16_8_;
          return mVar25;
        }
        if (iVar20 < iVar10) {
          iVar10 = iVar20;
        }
        if (*(int *)((int)register0x00000020 + 0x10) != iVar9) {
          *(int *)((int)register0x00000020 + -0xb8) = iVar10;
          *(undefined8 *)((int)register0x00000020 + -0x110) = 0x719649;
          runtime::runtime_memmove(*(int *)((int)register0x00000020 + 0x10),iVar9,iVar10);
          iVar10 = *(int *)((int)register0x00000020 + -0xb8);
        }
        mVar24.~r1.tab = (net_Addr_itab *)&net::_net_UDPAddr__implements__net_Addr__itab;
        mVar24.~r0 = iVar10;
        mVar24.~r1.data =
             (unsafe_Pointer)*(undefined8 *)(*(int *)((int)register0x00000020 + 8) + 0x28);
        mVar24.~r2 = (error)ZEXT816(0);
        return mVar24;
      }
      self = *(pxcloud_next_internal_tunnel_muxPC **)((int)register0x00000020 + 8);
    } while( true );
  }
  goto LAB_007196d2;
LAB_007196be:
  *(undefined8 *)((int)register0x00000020 + -0x110) = 0x7196d1;
  e.data = &gostr_time__Stop_called_on_uninitializ;
  e.tab = (interface____itab *)&string___String_type;
  runtime::runtime_gopanic(e);
  self = extraout_RAX;
  iVar11 = extraout_RCX;
  puVar13 = e.data;
  iVar16 = extraout_RDI;
LAB_007196d2:
  *(pxcloud_next_internal_tunnel_muxPC **)(puVar14 + 8) = self;
  *(uint8 **)(puVar14 + 0x10) = puVar13;
  *(int *)(puVar14 + 0x18) = iVar11;
  *(int *)(puVar14 + 0x20) = iVar16;
  *(undefined8 *)(puVar14 + -8) = 0x7196eb;
  runtime::runtime_morestack_noctxt();
  self = *(pxcloud_next_internal_tunnel_muxPC **)(puVar14 + 8);
  puVar13 = *(uint8 **)(puVar14 + 0x10);
  iVar11 = *(int *)(puVar14 + 0x18);
  iVar16 = *(int *)(puVar14 + 0x20);
  register0x00000020 = (BADSPACEBASE *)puVar14;
  unaff_RBP = puVar15;
  goto code_r0x00719340;
}

